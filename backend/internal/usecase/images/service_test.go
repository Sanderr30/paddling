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

func (f fetchFunc) Fetch(ctx context.Context, u *url.URL) (Fetched, error) {
	return f(ctx, u)
}

func TestSourceErrors(t *testing.T) {
	knownSources := []string{"https://news.example"}
	tests := []struct {
		name                    string
		sources                 []string
		listErr, fetchErr, want error
	}{
		{name: "unavailable source list", listErr: errors.New("connection lost"), want: ErrSourceLookup},
		{name: "unregistered source", want: ErrUnknownSource},
		{name: "missing image", sources: knownSources, fetchErr: ErrUpstreamStatus, want: ErrUpstreamStatus},
		{name: "document instead of image", sources: knownSources, want: ErrContentType},
		{name: "image over limit", sources: knownSources, fetchErr: ErrTooLarge, want: ErrTooLarge},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			listSources := func(context.Context) ([]string, error) {
				return tt.sources, tt.listErr
			}
			fetch := func(context.Context, *url.URL) (Fetched, error) {
				if len(tt.sources) == 0 {
					t.Fatal("unexpected source request")
				}

				return Fetched{
					Data:         []byte("article"),
					DeclaredType: "text/plain",
					DetectedType: "text/plain",
				}, tt.fetchErr
			}
			service := New(listSources, fetchFunc(fetch))

			_, err := service.Get(t.Context(), "https://news.example/photo")
			if !errors.Is(err, tt.want) {
				t.Fatalf("error %v, want %v", err, tt.want)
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

	svg := []byte(`<?xml version="1.0"?><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16"><circle cx="8" cy="8" r="6"/></svg>`)
	tests := []struct {
		header, want string
		data         []byte
	}{
		{header: "image/png", want: "image/png", data: icon.Bytes()},
		{header: "image/avif", want: "image/avif", data: avif},
		{header: "image/svg+xml; charset=utf-8", want: "image/svg+xml", data: svg},
		{header: "image/x-png", want: "image/png", data: icon.Bytes()},
	}

	const target = "https://news.example/assets/picture"
	listSources := func(context.Context) ([]string, error) {
		return []string{"https://news.example"}, nil
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			fetch := func(_ context.Context, u *url.URL) (Fetched, error) {
				if u.String() != target {
					t.Fatalf("unexpected URL %s", u)
				}

				return Fetched{
					Data:         tt.data,
					DeclaredType: tt.header,
					DetectedType: tt.want,
				}, nil
			}
			service := New(listSources, fetchFunc(fetch))

			image, err := service.Get(t.Context(), target)
			if err != nil || image.MediaType != tt.want || !bytes.Equal(image.Data, tt.data) {
				t.Fatalf("media type %q, error %v", image.MediaType, err)
			}
		})
	}
}
