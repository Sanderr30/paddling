package images

import (
	"context"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"time"

	"github.com/Sanderr30/paddling/backend/internal/httpapi"
	"github.com/jackc/pgx/v5/pgxpool"
)

const maxImageBytes = 8 << 20

type proxy struct {
	knownSource func(context.Context, *url.URL) (bool, error)
	client      *http.Client
}

func Register(mux *http.ServeMux, db *pgxpool.Pool) {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	transport.DialContext = dialSource
	client := &http.Client{
		Timeout:       10 * time.Second,
		Transport:     transport,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	p := proxy{knownSource: sourceLookup(db), client: client}
	mux.HandleFunc("GET /api/images/proxy", p.serve)
}

func sourceLookup(db *pgxpool.Pool) func(context.Context, *url.URL) (bool, error) {
	return func(ctx context.Context, image *url.URL) (bool, error) {
		// Inactive sources may still have published articles with images.
		rows, err := db.Query(ctx, "SELECT base_url FROM sources")
		if err != nil {
			return false, err
		}
		defer rows.Close()
		for rows.Next() {
			var raw string
			if err := rows.Scan(&raw); err != nil {
				return false, err
			}
			base, err := url.Parse(raw)
			if err != nil || !strings.EqualFold(base.Hostname(), image.Hostname()) {
				continue
			}
			port := image.Port()
			if port == "" || (image.Scheme == "http" && port == "80") || (image.Scheme == "https" && port == "443") || port == base.Port() {
				return true, nil
			}
		}
		return false, rows.Err()
	}
}

// Dial the public IP that was checked, while letting the HTTP transport keep
// the registered hostname for TLS and Host.
func dialSource(ctx context.Context, network, address string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return nil, err
	}
	ips, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
	if err != nil {
		return nil, err
	}
	var dialer net.Dialer
	for _, ip := range ips {
		ip = ip.Unmap()
		if !isPublic(ip) {
			continue
		}
		conn, err := dialer.DialContext(ctx, network, net.JoinHostPort(ip.String(), port))
		if err == nil {
			return conn, nil
		}
	}
	return nil, fmt.Errorf("no reachable public address for %s", host)
}

var sharedIPv4 = netip.MustParsePrefix("100.64.0.0/10")

func isPublic(ip netip.Addr) bool {
	return ip.IsGlobalUnicast() && !ip.IsPrivate() && !sharedIPv4.Contains(ip)
}

func (p proxy) serve(w http.ResponseWriter, r *http.Request) {
	target, err := url.Parse(r.URL.Query().Get("url"))
	if err != nil || target.Hostname() == "" || target.User != nil || (target.Scheme != "http" && target.Scheme != "https") {
		httpapi.Error(w, http.StatusBadRequest, "Невалидный URL картинки")
		return
	}
	known, err := p.knownSource(r.Context(), target)
	if err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "Не удалось проверить источник картинки")
		return
	}
	if !known {
		httpapi.Error(w, http.StatusBadRequest, "URL картинки не относится к известному источнику")
		return
	}
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, target.String(), nil)
	if err != nil {
		httpapi.Error(w, http.StatusBadRequest, "Невалидный URL картинки")
		return
	}
	resp, err := p.client.Do(req)
	if err != nil {
		httpapi.Error(w, http.StatusNotFound, "Не удалось получить картинку")
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		httpapi.Error(w, http.StatusNotFound, "Источник картинки недоступен")
		return
	}
	if resp.ContentLength > maxImageBytes {
		httpapi.Error(w, http.StatusBadRequest, "Размер картинки превышает лимит")
		return
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxImageBytes+1))
	if err != nil {
		httpapi.Error(w, http.StatusNotFound, "Не удалось получить картинку")
		return
	}
	if len(data) > maxImageBytes {
		httpapi.Error(w, http.StatusBadRequest, "Размер картинки превышает лимит")
		return
	}
	declared, _, _ := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	detected := http.DetectContentType(data)
	if !rasterType(detected) || declared != detected {
		httpapi.Error(w, http.StatusBadRequest, "URL не является поддерживаемой растровой картинкой")
		return
	}
	w.Header().Set("Content-Type", detected)
	w.Header().Set("Cache-Control", "max-age=86400, public")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

func rasterType(mediaType string) bool {
	switch mediaType {
	case "image/png", "image/jpeg", "image/gif", "image/webp", "image/bmp", "image/x-icon":
		return true
	}
	return false
}
