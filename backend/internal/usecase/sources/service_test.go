package sources

import (
	"errors"
	"slices"
	"testing"

	"github.com/Sanderr30/paddling/backend/internal/validation"
)

func TestInputValidation(t *testing.T) {
	slug := "feed-2"
	badSlug := "bad_slug"
	blank := ""

	tests := []struct {
		name       string
		sourceName string
		slug       *string
		baseURL    string
		want       validation.Problems
	}{
		{name: "create", sourceName: "Name", slug: &slug, baseURL: "https://example.com/feed"},
		{name: "update", sourceName: "Second name", baseURL: "https://example.com/feed"},
		{name: "IPv6 address", sourceName: "Name", baseURL: "http://[::1]:8000/"},
		{
			name: "blank fields on create", sourceName: " ", slug: &blank,
			want: validation.Problems{
				{Field: "name", Rule: validation.Blank},
				{Field: "slug", Rule: validation.Blank},
				{Field: "base_url", Rule: validation.Blank},
			},
		},
		{
			name: "blank fields on update", sourceName: " ",
			want: validation.Problems{
				{Field: "name", Rule: validation.Blank},
				{Field: "base_url", Rule: validation.Blank},
			},
		},
		{
			name: "blank name before format checks", sourceName: " ", slug: &badSlug, baseURL: "ftp://example.com",
			want: validation.Problems{{Field: "name", Rule: validation.Blank}},
		},
		{
			name: "invalid slug", sourceName: "Name", slug: &badSlug, baseURL: "https://example.com/feed",
			want: validation.Problems{{Field: "slug", Rule: validation.InvalidSlug, Value: badSlug}},
		},
		{
			name: "invalid slug before invalid URL", sourceName: "Name", slug: &badSlug, baseURL: "ftp://example.com",
			want: validation.Problems{{Field: "slug", Rule: validation.InvalidSlug, Value: badSlug}},
		},
		{
			name: "FTP URL", sourceName: "Name", slug: &slug, baseURL: "ftp://example.com",
			want: validation.Problems{{Field: "base_url", Rule: validation.InvalidURL, Value: "ftp://example.com"}},
		},
		{
			name: "URL without scheme", sourceName: "Name", slug: &slug, baseURL: "//example.com",
			want: validation.Problems{{Field: "base_url", Rule: validation.InvalidURL, Value: "//example.com"}},
		},
		{
			name: "space in URL", sourceName: "Name", slug: &slug, baseURL: "https://example.com/with space",
			want: validation.Problems{{Field: "base_url", Rule: validation.InvalidURL, Value: "https://example.com/with space"}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validate(tt.sourceName, tt.slug, tt.baseURL)
			if tt.want == nil {
				if err != nil {
					t.Fatal(err)
				}
				return
			}

			var got validation.Problems
			if !errors.As(err, &got) || !slices.Equal(got, tt.want) {
				t.Fatalf("validation error = %#v, want %#v", err, tt.want)
			}
		})
	}
}
