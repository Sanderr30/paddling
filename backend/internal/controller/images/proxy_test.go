package images

import (
	"bytes"
	"context"
	"encoding/base64"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	usecase "github.com/Sanderr30/paddling/backend/internal/usecase/images"
)

type fetchFunc func(context.Context, *url.URL) (usecase.Fetched, error)

func (f fetchFunc) Fetch(ctx context.Context, u *url.URL) (usecase.Fetched, error) {
	return f(ctx, u)
}

func imageHandler(sources []string, f fetchFunc) http.Handler {
	mux := http.NewServeMux()
	Register(mux, usecase.New(func(context.Context) ([]string, error) { return sources, nil }, f))
	return mux
}

func TestImageSourceResponses(t *testing.T) {
	for _, tc := range []struct {
		name     string
		sources  []string
		fetchErr error
		want     int
	}{
		{"unregistered source", nil, nil, 400},
		{"missing image", []string{"https://news.example"}, usecase.ErrUpstreamStatus, 404},
		{"document instead of image", []string{"https://news.example"}, nil, 400},
		{"image over limit", []string{"https://news.example"}, usecase.ErrTooLarge, 400},
	} {
		t.Run(tc.name, func(t *testing.T) {
			handler := imageHandler(tc.sources, func(context.Context, *url.URL) (usecase.Fetched, error) {
				if len(tc.sources) == 0 {
					t.Fatal("unexpected source request")
				}
				return usecase.Fetched{Data: []byte("article"), DeclaredType: "text/plain", DetectedType: "text/plain"}, tc.fetchErr
			})
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/images/proxy?url=https://news.example/article", nil))
			if w.Code != tc.want {
				t.Errorf("status = %d, want %d", w.Code, tc.want)
			}
		})
	}
}

func TestRegisteredArticleImages(t *testing.T) {
	// A 16x16 blue still encoded locally with FFmpeg's AV1 encoder.
	const sample = "AAAAIGZ0eXBhdmlmAAAAAGF2aWZtaWYxbWlhZk1BMUIAAAD5bWV0YQAAAAAAAAAvaGRscgAAAAAAAAAAcGljdAAAAAAAAAAAAAAAAFBpY3R1cmVIYW5kbGVyAAAAAA5waXRtAAAAAAABAAAAHmlsb2MAAAAARAAAAQABAAAAAQAAASEAAAAkAAAAKGlpbmYAAAAAAAEAAAAaaW5mZQIAAAAAAQAAYXYwMUNvbG9yAAAAAGppcHJwAAAAS2lwY28AAAAUaXNwZQAAAAAAAAAQAAAAEAAAABBwaXhpAAAAAAMICAgAAAAMYXYxQ4EADAAAAAATY29scm5jbHgAAgACAAIAAAAAF2lwbWEAAAAAAAAAAQABBAECgwQAAAAsbWRhdAoKAgAABUz/xq+QBDIWEACXgBBAggAAEABcExrLaBSWGrEdoA=="
	avif, err := base64.StdEncoding.DecodeString(sample)
	if err != nil {
		t.Fatal(err)
	}
	var icon bytes.Buffer
	if err := png.Encode(&icon, image.NewRGBA(image.Rect(0, 0, 1, 1))); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		header, want string
		data         []byte
	}{
		{"image/png", "image/png", icon.Bytes()},
		{"image/avif", "image/avif", avif},
		{"image/svg+xml; charset=utf-8", "image/svg+xml", []byte(`<?xml version="1.0"?><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16"><circle cx="8" cy="8" r="6"/></svg>`)},
		{"image/x-png", "image/png", icon.Bytes()},
	} {
		t.Run(tc.want, func(t *testing.T) {
			target := "https://news.example/assets/picture"
			handler := imageHandler([]string{"https://news.example"}, func(_ context.Context, u *url.URL) (usecase.Fetched, error) {
				if u.String() != target {
					t.Fatalf("unexpected target %s", u)
				}
				return usecase.Fetched{Data: tc.data, DeclaredType: tc.header, DetectedType: http.DetectContentType(tc.data)}, nil
			})
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/images/proxy?url="+url.QueryEscape(target), nil))
			if w.Code != http.StatusOK || w.Header().Get("Content-Type") != tc.want || !bytes.Equal(w.Body.Bytes(), tc.data) {
				t.Fatalf("unexpected status or response for %s: %d", tc.want, w.Code)
			}
			if w.Header().Get("X-Content-Type-Options") != "nosniff" || w.Header().Get("Cache-Control") != "max-age=86400, public" {
				t.Fatal("missing image response headers")
			}
			if tc.want == "image/svg+xml" {
				policy := w.Header().Get("Content-Security-Policy")
				if !strings.Contains(policy, "sandbox") || !strings.Contains(policy, "default-src 'none'") {
					t.Fatalf("missing SVG content policy: %s", policy)
				}
			}
		})
	}
}
