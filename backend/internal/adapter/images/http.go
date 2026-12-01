package images

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"time"

	usecase "github.com/Sanderr30/paddling/backend/internal/usecase/images"
)

type Client struct {
	http *http.Client
}

func New() *Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	transport.DialContext = dialSource

	client := &http.Client{
		Timeout:   10 * time.Second,
		Transport: transport,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	return &Client{http: client}
}

func (c *Client) Fetch(ctx context.Context, target *url.URL) (usecase.Fetched, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target.String(), nil)
	if err != nil {
		return usecase.Fetched{}, usecase.ErrInvalidURL
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return usecase.Fetched{}, usecase.ErrFetch
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return usecase.Fetched{}, usecase.ErrUpstreamStatus
	}
	if resp.ContentLength > usecase.MaxBytes {
		return usecase.Fetched{}, usecase.ErrTooLarge
	}

	data, err := io.ReadAll(io.LimitReader(resp.Body, usecase.MaxBytes+1))
	if err != nil {
		return usecase.Fetched{}, usecase.ErrFetch
	}
	if len(data) > usecase.MaxBytes {
		return usecase.Fetched{}, usecase.ErrTooLarge
	}

	return usecase.Fetched{
		Data:         data,
		DeclaredType: resp.Header.Get("Content-Type"),
		DetectedType: http.DetectContentType(data),
	}, nil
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
