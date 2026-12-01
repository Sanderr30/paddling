package auth

import (
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v4"
)

func TestJJWTCompatibility(t *testing.T) {
	// JJWT 0.12.6 generated these sessions with the legacy JwtService's claims,
	// Jwts.builder().signWith(key), and UTF-8 test keys of 32, 48, and 64 bytes.
	start := time.Date(2021, 1, 1, 0, 0, 0, 0, time.UTC)
	end := start.Add(12 * time.Hour)
	current := start

	previous := jwt.TimeFunc
	jwt.TimeFunc = func() time.Time { return current }
	t.Cleanup(func() { jwt.TimeFunc = previous })

	tests := []struct {
		algo   string
		length int
		legacy string
	}{
		{
			algo:   "HS256",
			length: 32,
			legacy: "eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiJlZGl0b3IiLCJpYXQiOjE2MDk0NTkyMDAsImV4cCI6MTYwOTUwMjQwMH0.F1sAvJsSTMIBCaoMam69U47O1QYjcWobrVJKfhkZ67c",
		},
		{
			algo:   "HS384",
			length: 48,
			legacy: "eyJhbGciOiJIUzM4NCJ9.eyJzdWIiOiJlZGl0b3IiLCJpYXQiOjE2MDk0NTkyMDAsImV4cCI6MTYwOTUwMjQwMH0.v2T9JAX2tWoSgqHXU3S_2Qr1hs_-5dQnZt84RjS2_fAFC4oPrY0S7hVTC0QT1bpN",
		},
		{
			algo:   "HS512",
			length: 64,
			legacy: "eyJhbGciOiJIUzUxMiJ9.eyJzdWIiOiJlZGl0b3IiLCJpYXQiOjE2MDk0NTkyMDAsImV4cCI6MTYwOTUwMjQwMH0.jL0tLiUS8q4cVLecsvECtaJSRwVIqpsj5LYfO2JRbcH2cYVg0fR6I68h0OzpRKUYiUGAP5GtOgOF1_yjo5QFcQ",
		},
	}

	for _, tc := range tests {
		t.Run(tc.algo, func(t *testing.T) {
			secret := strings.Repeat("é", tc.length/2)
			sessions, err := NewJWT(secret)
			if err != nil {
				t.Fatal(err)
			}

			issued, err := sessions.Issue("editor", start, end)
			if err != nil {
				t.Fatal(err)
			}

			current = start.Add(time.Hour)
			for _, token := range []string{tc.legacy, issued} {
				if !sessions.Valid(token) {
					t.Error("valid session rejected")
				}

				var claims jwt.RegisteredClaims
				_, err := jwt.ParseWithClaims(
					token,
					&claims,
					func(*jwt.Token) (any, error) { return []byte(secret), nil },
					jwt.WithValidMethods([]string{tc.algo}),
				)
				if err != nil {
					t.Fatal(err)
				}
				if claims.Subject != "editor" ||
					claims.IssuedAt == nil || !claims.IssuedAt.Equal(start) ||
					claims.ExpiresAt == nil || !claims.ExpiresAt.Equal(end) {
					t.Error("unexpected session claims")
				}
			}

			current = end.Add(time.Second)
			if sessions.Valid(tc.legacy) || sessions.Valid(issued) {
				t.Error("expired session accepted")
			}
		})
	}
}
