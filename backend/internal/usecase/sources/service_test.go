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
	for _, tc := range []struct {
		name, baseURL string
		slug          *string
		want          validation.Problems
	}{
		{"Name", "https://example.com/feed", &slug, nil},
		{"Second name", "https://example.com/feed", nil, nil},
		{"Name", "http://[::1]:8000/", nil, nil},
		{" ", "", &blank, validation.Problems{
			{Field: "name", Rule: validation.Blank},
			{Field: "slug", Rule: validation.Blank},
			{Field: "base_url", Rule: validation.Blank},
		}},
		{" ", "", nil, validation.Problems{
			{Field: "name", Rule: validation.Blank},
			{Field: "base_url", Rule: validation.Blank},
		}},
		{" ", "ftp://example.com", &badSlug, validation.Problems{{Field: "name", Rule: validation.Blank}}},
		{"Name", "https://example.com/feed", &badSlug, validation.Problems{{Field: "slug", Rule: validation.InvalidSlug, Value: badSlug}}},
		{"Name", "ftp://example.com", &badSlug, validation.Problems{{Field: "slug", Rule: validation.InvalidSlug, Value: badSlug}}},
		{"Name", "ftp://example.com", &slug, validation.Problems{{Field: "base_url", Rule: validation.InvalidURL, Value: "ftp://example.com"}}},
		{"Name", "//example.com", &slug, validation.Problems{{Field: "base_url", Rule: validation.InvalidURL, Value: "//example.com"}}},
		{"Name", "https://example.com/with space", &slug, validation.Problems{{Field: "base_url", Rule: validation.InvalidURL, Value: "https://example.com/with space"}}},
	} {
		err := validate(tc.name, tc.slug, tc.baseURL)
		if tc.want == nil {
			if err != nil {
				t.Fatal(err)
			}
			continue
		}
		var got validation.Problems
		if !errors.As(err, &got) || !slices.Equal(got, tc.want) {
			t.Fatalf("validation(%q, %v, %q) = %#v, want %#v", tc.name, tc.slug, tc.baseURL, err, tc.want)
		}
	}
}
