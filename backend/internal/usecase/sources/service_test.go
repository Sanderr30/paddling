package sources

import (
	"strings"
	"testing"
)

func TestInputValidation(t *testing.T) {
	slug := "feed-2"
	badSlug := "bad_slug"
	blank := ""
	for _, tc := range []struct {
		name, baseURL string
		slug          *string
		invalid       string
	}{
		{"Name", "https://example.com/feed", &slug, ""},
		{"Second name", "https://example.com/feed", nil, ""},
		{"Name", "http://[::1]:8000/", nil, ""},
		{" ", "", &blank, "name: Поле 'name'"},
		{"Name", "https://example.com/feed", &badSlug, "Невалидный slug"},
		{"Name", "ftp://example.com", &slug, "Невалидный URL"},
		{"Name", "//example.com", &slug, "Невалидный URL"},
		{"Name", "https://example.com/with space", &slug, "Невалидный URL"},
	} {
		err := validate(tc.name, tc.slug, tc.baseURL)
		if tc.invalid == "" {
			if err != nil {
				t.Fatal(err)
			}
		} else if err == nil || !strings.Contains(err.Error(), tc.invalid) {
			t.Fatalf("validation error = %v, want %q", err, tc.invalid)
		}
	}
}
