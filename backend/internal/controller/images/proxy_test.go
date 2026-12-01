package images

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	usecase "github.com/Sanderr30/paddling/backend/internal/usecase/images"
)

type getFunc func(context.Context, string) (usecase.Image, error)

func (f getFunc) Get(ctx context.Context, target string) (usecase.Image, error) {
	return f(ctx, target)
}

func TestProxyResponse(t *testing.T) {
	for _, tc := range []struct{ mediaType, policy string }{
		{"image/png", ""},
		{"image/avif", ""},
		{"image/svg+xml", "sandbox; default-src 'none'; style-src 'unsafe-inline'"},
	} {
		t.Run(tc.mediaType, func(t *testing.T) {
			const target = "https://news.example/cover?version=2"
			const data = "article image"
			mux := http.NewServeMux()
			Register(mux, getFunc(func(_ context.Context, u string) (usecase.Image, error) {
				if u != target {
					t.Fatalf("source = %s", u)
				}
				return usecase.Image{Data: []byte(data), MediaType: tc.mediaType}, nil
			}))
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/images/proxy?url="+url.QueryEscape(target), nil))
			if w.Code != http.StatusOK || w.Body.String() != data {
				t.Fatalf("status %d or wrong image response", w.Code)
			}
			for key, want := range map[string]string{
				"Content-Type":            tc.mediaType,
				"Content-Security-Policy": tc.policy,
				"Cache-Control":           "max-age=86400, public",
				"X-Content-Type-Options":  "nosniff",
			} {
				if got := w.Header().Get(key); got != want {
					t.Errorf("%s = %q, want %q", key, got, want)
				}
			}
		})
	}
}

func TestProxyErrors(t *testing.T) {
	for _, tc := range []struct {
		err    error
		status int
	}{
		{usecase.ErrInvalidURL, 400}, {usecase.ErrUnknownSource, 400}, {usecase.ErrContentType, 400}, {usecase.ErrTooLarge, 400},
		{usecase.ErrFetch, 404}, {usecase.ErrUpstreamStatus, 404}, {usecase.ErrSourceLookup, 500},
	} {
		t.Run(tc.err.Error(), func(t *testing.T) {
			mux := http.NewServeMux()
			Register(mux, getFunc(func(context.Context, string) (usecase.Image, error) { return usecase.Image{}, tc.err }))
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/images/proxy?url=https://news.example/cover", nil))
			var body struct {
				Message string `json:"message"`
			}
			if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if w.Code != tc.status || body.Message != tc.err.Error() {
				t.Fatalf("status %d, body %s", w.Code, w.Body.String())
			}
		})
	}
}
