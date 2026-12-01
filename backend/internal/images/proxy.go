package images

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/xml"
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
	mediaType := imageType(resp.Header.Get("Content-Type"), data)
	if mediaType == "" {
		httpapi.Error(w, http.StatusBadRequest, "URL не является поддерживаемой картинкой")
		return
	}
	if mediaType == "image/svg+xml" {
		w.Header().Set("Content-Security-Policy", "sandbox; default-src 'none'; style-src 'unsafe-inline'")
	}
	w.Header().Set("Content-Type", mediaType)
	w.Header().Set("Cache-Control", "max-age=86400, public")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

func imageType(header string, data []byte) string {
	declared, _, err := mime.ParseMediaType(header)
	if err != nil {
		return ""
	}
	switch declared {
	case "image/svg+xml":
		if isSVG(data) {
			return declared
		}
		return ""
	case "image/avif", "image/avif-sequence":
		if isAVIF(data) {
			return "image/avif"
		}
		return ""
	case "image/pjpeg", "image/jpg":
		declared = "image/jpeg"
	case "image/x-png":
		declared = "image/png"
	case "image/vnd.microsoft.icon":
		declared = "image/x-icon"
	case "image/x-ms-bmp":
		declared = "image/bmp"
	case "image/png", "image/jpeg", "image/gif", "image/webp", "image/bmp", "image/x-icon":
	default:
		return ""
	}
	if declared == http.DetectContentType(data) {
		return declared
	}
	return ""
}

func isSVG(data []byte) bool {
	decoder := xml.NewDecoder(bytes.NewReader(bytes.TrimPrefix(data, []byte{0xef, 0xbb, 0xbf})))
	foundRoot := false
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			return foundRoot
		}
		if err != nil {
			return false
		}
		switch tok := token.(type) {
		case xml.StartElement:
			if foundRoot || tok.Name.Space != "http://www.w3.org/2000/svg" || tok.Name.Local != "svg" {
				return false
			}
			if err := decoder.Skip(); err != nil {
				return false
			}
			foundRoot = true
		case xml.CharData:
			if len(bytes.TrimSpace(tok)) != 0 {
				return false
			}
		}
	}
}

// An AVIF file identifies itself with the avif or avis major or compatible
// brand in its ISO Base Media File Format file-type box.
func isAVIF(data []byte) bool {
	if len(data) < 16 || string(data[4:8]) != "ftyp" {
		return false
	}
	end := uint64(binary.BigEndian.Uint32(data[:4]))
	headerSize := 8
	switch end {
	case 0:
		end = uint64(len(data))
	case 1:
		end = binary.BigEndian.Uint64(data[8:16])
		headerSize = 16
	}
	if end > uint64(len(data)) || end < uint64(headerSize+8) || (end-uint64(headerSize))%4 != 0 {
		return false
	}
	for pos := headerSize; pos < int(end); pos += 4 {
		if pos == headerSize+4 {
			continue
		} // Minor version, not a brand.
		brand := string(data[pos : pos+4])
		if brand == "avif" || brand == "avis" {
			return true
		}
	}
	return false
}
