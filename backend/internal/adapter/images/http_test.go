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

func (f transportFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestFetchSource(t *testing.T) {
	target, err := url.Parse("https://news.example/cover.png")
	if err != nil {
		t.Fatal(err)
	}

	body := []byte("\x89PNG\r\n\x1a\n")
	tests := []struct {
		name    string
		status  int
		size    int64
		wantErr error
	}{
		{name: "image", status: http.StatusOK, size: int64(len(body))},
		{name: "missing image", status: http.StatusNotFound, wantErr: usecase.ErrUpstreamStatus},
		{name: "large image", status: http.StatusOK, size: usecase.MaxBytes + 1, wantErr: usecase.ErrTooLarge},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := New()
			client.http.Transport = transportFunc(func(r *http.Request) (*http.Response, error) {
				if r.Method != http.MethodGet || r.URL.String() != target.String() {
					t.Fatalf("unexpected request %s %s", r.Method, r.URL)
				}

				return &http.Response{
					StatusCode:    tt.status,
					ContentLength: tt.size,
					Header:        http.Header{"Content-Type": {"image/png"}},
					Body:          io.NopCloser(bytes.NewReader(body)),
				}, nil
			})

			got, err := client.Fetch(t.Context(), target)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error %v, want %v", err, tt.wantErr)
			}
			if err == nil && (got.DeclaredType != "image/png" || got.DetectedType != "image/png" || !bytes.Equal(got.Data, body)) {
				t.Fatal("image data or type changed")
			}
		})
	}
}
