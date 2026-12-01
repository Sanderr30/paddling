package images

import (
	"context"
	"errors"
	"net/url"
	"strings"
)

// MaxBytes is the read limit for one proxied response.
const MaxBytes = 8 << 20

var (
	ErrInvalidURL     = errors.New("invalid image URL")
	ErrSourceLookup   = errors.New("image source lookup failed")
	ErrUnknownSource  = errors.New("unknown image source")
	ErrFetch          = errors.New("image fetch failed")
	ErrUpstreamStatus = errors.New("image source unavailable")
	ErrTooLarge       = errors.New("image exceeds size limit")
	ErrContentType    = errors.New("unsupported image type")
)

type Fetched struct {
	Data         []byte
	DeclaredType string
	DetectedType string
}

type Fetcher interface {
	Fetch(ctx context.Context, target *url.URL) (Fetched, error)
}

type Image struct {
	Data      []byte
	MediaType string
}

type Service struct {
	listBaseURLs func(context.Context) ([]string, error)
	fetcher      Fetcher
}

func New(listBaseURLs func(context.Context) ([]string, error), fetcher Fetcher) *Service {
	return &Service{
		listBaseURLs: listBaseURLs,
		fetcher:      fetcher,
	}
}

func (s *Service) Get(ctx context.Context, raw string) (Image, error) {
	target, err := url.Parse(raw)
	if err != nil || target.Hostname() == "" || target.User != nil ||
		(target.Scheme != "http" && target.Scheme != "https") {
		return Image{}, ErrInvalidURL
	}

	sources, err := s.listBaseURLs(ctx)
	if err != nil {
		return Image{}, ErrSourceLookup
	}
	if !knownSource(target, sources) {
		return Image{}, ErrUnknownSource
	}

	result, err := s.fetcher.Fetch(ctx, target)
	if err != nil {
		return Image{}, err
	}

	mediaType := imageType(result.DeclaredType, result.DetectedType, result.Data)
	if mediaType == "" {
		return Image{}, ErrContentType
	}

	return Image{Data: result.Data, MediaType: mediaType}, nil
}

func knownSource(image *url.URL, baseURLs []string) bool {
	for _, raw := range baseURLs {
		base, err := url.Parse(raw)
		if err != nil || !strings.EqualFold(base.Hostname(), image.Hostname()) {
			continue
		}

		port := image.Port()
		if port == "" || (image.Scheme == "http" && port == "80") ||
			(image.Scheme == "https" && port == "443") || port == base.Port() {
			return true
		}
	}

	return false
}
