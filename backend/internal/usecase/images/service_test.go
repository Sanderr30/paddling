package images

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"image"
	"image/png"
	"net/url"
	"testing"
)

type fetchFunc func(context.Context, *url.URL) (Fetched, error)

func (f fetchFunc) Fetch(ctx context.Context, u *url.URL) (Fetched, error) { return f(ctx, u) }

func TestSourceErrors(t *testing.T) {
	for _, tc := range []struct {
		name                    string
		sources                 []string
		listErr, fetchErr, want error
	}{
		{"unavailable source list", nil, errors.New("connection lost"), nil, ErrSourceLookup},
		{"unregistered source", nil, nil, nil, ErrUnknownSource},
		{"missing image", []string{"https://news.example"}, nil, ErrUpstreamStatus, ErrUpstreamStatus},
		{"document instead of image", []string{"https://news.example"}, nil, nil, ErrContentType},
		{"image over limit", []string{"https://news.example"}, nil, ErrTooLarge, ErrTooLarge},
	} {
		t.Run(tc.name, func(t *testing.T) {
			service := New(func(context.Context) ([]string, error) { return tc.sources, tc.listErr }, fetchFunc(func(context.Context, *url.URL) (Fetched, error) {
				if len(tc.sources) == 0 {
					t.Fatal("unexpected source request")
				}
				return Fetched{Data: []byte("article"), DeclaredType: "text/plain", DetectedType: "text/plain"}, tc.fetchErr
			}))
			if _, err := service.Get(t.Context(), "https://news.example/photo"); !errors.Is(err, tc.want) {
				t.Fatalf("error %v, want %v", err, tc.want)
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
			service := New(func(context.Context) ([]string, error) { return []string{"https://news.example"}, nil }, fetchFunc(func(_ context.Context, u *url.URL) (Fetched, error) {
				if u.String() != target {
					t.Fatalf("unexpected URL %s", u)
				}
				return Fetched{Data: tc.data, DeclaredType: tc.header, DetectedType: tc.want}, nil
			}))
			image, err := service.Get(t.Context(), target)
			if err != nil || image.MediaType != tc.want || !bytes.Equal(image.Data, tc.data) {
				t.Fatalf("media type %q, error %v", image.MediaType, err)
			}
		})
	}
}
