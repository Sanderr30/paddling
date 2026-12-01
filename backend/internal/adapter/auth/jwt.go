package auth

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v4"
)

type JWT struct {
	key    []byte
	method *jwt.SigningMethodHMAC
}

func NewJWT(secret string) (*JWT, error) {
	// JJWT chooses the HMAC algorithm by the byte length of the UTF-8 key.
	var method *jwt.SigningMethodHMAC

	switch {
	case len(secret) >= 64:
		method = jwt.SigningMethodHS512
	case len(secret) >= 48:
		method = jwt.SigningMethodHS384
	case len(secret) >= 32:
		method = jwt.SigningMethodHS256
	default:
		return nil, errors.New("must be at least 32 bytes")
	}

	return &JWT{
		key:    []byte(secret),
		method: method,
	}, nil
}

func (j *JWT) Issue(username string, issuedAt, expiresAt time.Time) (string, error) {
	claims := jwt.RegisteredClaims{
		Subject:   username,
		IssuedAt:  jwt.NewNumericDate(issuedAt),
		ExpiresAt: jwt.NewNumericDate(expiresAt),
	}
	token := jwt.NewWithClaims(j.method, claims)

	return token.SignedString(j.key)
}

func (j *JWT) Valid(token string) bool {
	var claims jwt.RegisteredClaims
	parsed, err := jwt.ParseWithClaims(
		token,
		&claims,
		func(*jwt.Token) (any, error) { return j.key, nil },
		jwt.WithValidMethods([]string{j.method.Alg()}),
	)
	if err != nil {
		return false
	}

	return parsed.Valid && claims.Subject != "" && claims.ExpiresAt != nil
}
