package images

import (
	"bytes"
	"context"
	"encoding/base64"
	"image"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestRegisteredArticleImage(t *testing.T) {
	var data bytes.Buffer
	if err := png.Encode(&data, image.NewRGBA(image.Rect(0, 0, 1, 1))); err != nil {
		t.Fatal(err)
	}
	target := "https://news.example/assets/picture.png"
	p := proxy{
		knownSource: func(_ context.Context, u *url.URL) (bool, error) { return u.Hostname() == "news.example", nil },
		client: &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			if r.URL.String() != target || r.Method != http.MethodGet {
				t.Fatalf("unexpected request %s %s", r.Method, r.URL)
			}
			return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"image/png"}}, Body: io.NopCloser(bytes.NewReader(data.Bytes()))}, nil
		})},
	}
	w := httptest.NewRecorder()
	p.serve(w, httptest.NewRequest(http.MethodGet, "/api/images/proxy?url="+url.QueryEscape(target), nil))
	if w.Code != 200 || !bytes.Equal(w.Body.Bytes(), data.Bytes()) {
		t.Fatalf("unexpected image response %d", w.Code)
	}
	for key, value := range map[string]string{"Content-Type": "image/png", "X-Content-Type-Options": "nosniff", "Cache-Control": "max-age=86400, public"} {
		if w.Header().Get(key) != value {
			t.Errorf("%s = %q, want %q", key, w.Header().Get(key), value)
		}
	}
}

func TestImageSourceResponses(t *testing.T) {
	for _, tc := range []struct {
		name   string
		known  bool
		status int
		size   int64
		want   int
	}{
		{"unregistered source", false, 200, 0, 400},
		{"missing image", true, 404, 0, 404},
		{"document instead of image", true, 200, 0, 400},
		{"image over limit", true, 200, maxImageBytes + 1, 400},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := proxy{knownSource: func(context.Context, *url.URL) (bool, error) { return tc.known, nil },
				client: &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
					if !tc.known {
						t.Fatal("unexpected source request")
					}
					return &http.Response{StatusCode: tc.status, ContentLength: tc.size, Header: http.Header{"Content-Type": {"text/plain"}}, Body: io.NopCloser(strings.NewReader("article"))}, nil
				})},
			}
			w := httptest.NewRecorder()
			p.serve(w, httptest.NewRequest(http.MethodGet, "/api/images/proxy?url=https://news.example/article", nil))
			if w.Code != tc.want {
				t.Errorf("status = %d, want %d", w.Code, tc.want)
			}
		})
	}
}

func TestModernImageFormats(t *testing.T) {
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
		{"image/avif", "image/avif", avif},
		{"image/svg+xml; charset=utf-8", "image/svg+xml", []byte(`<?xml version="1.0"?><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16"><circle cx="8" cy="8" r="6"/></svg>`)},
		{"image/x-png", "image/png", icon.Bytes()},
	} {
		t.Run(tc.want, func(t *testing.T) {
			p := proxy{
				knownSource: func(context.Context, *url.URL) (bool, error) { return true, nil },
				client: &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
					return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {tc.header}}, Body: io.NopCloser(bytes.NewReader(tc.data))}, nil
				})},
			}
			w := httptest.NewRecorder()
			p.serve(w, httptest.NewRequest(http.MethodGet, "/api/images/proxy?url=https://news.example/photo", nil))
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
