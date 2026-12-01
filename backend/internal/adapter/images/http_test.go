package images

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"net/url"
	"testing"

	usecase "github.com/Sanderr30/paddling/backend/internal/usecase/images"
)

type transportFunc func(*http.Request) (*http.Response, error)

func (f transportFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestFetchSource(t *testing.T) {
	target, err := url.Parse("https://news.example/cover.png")
	if err != nil {
		t.Fatal(err)
	}
	body := []byte("\x89PNG\r\n\x1a\n")
	for _, tc := range []struct {
		name    string
		status  int
		size    int64
		wantErr error
	}{
		{"image", 200, int64(len(body)), nil}, {"missing image", 404, 0, usecase.ErrUpstreamStatus}, {"large image", 200, usecase.MaxBytes + 1, usecase.ErrTooLarge},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := New()
			c.http.Transport = transportFunc(func(r *http.Request) (*http.Response, error) {
				if r.Method != http.MethodGet || r.URL.String() != target.String() {
					t.Fatalf("unexpected request %s %s", r.Method, r.URL)
				}
				return &http.Response{StatusCode: tc.status, ContentLength: tc.size, Header: http.Header{"Content-Type": {"image/png"}}, Body: io.NopCloser(bytes.NewReader(body))}, nil
			})
			got, err := c.Fetch(t.Context(), target)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("error %v, want %v", err, tc.wantErr)
			}
			if err == nil && (got.DeclaredType != "image/png" || got.DetectedType != "image/png" || !bytes.Equal(got.Data, body)) {
				t.Fatal("image data or type changed")
			}
		})
	}
}
