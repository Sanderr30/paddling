package config

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
)

type Config struct {
	DatabaseURL   string
	ListenAddress string
	StaticDir     string
	APIKey        string
	JWTSecret     string
	AdminUsername string
	AdminPassword string
}

func Load() (Config, error) {
	dbPort, err := port("POSTGRES_PORT", "5432")
	if err != nil {
		return Config{}, err
	}
	listenPort, err := port("SERVER_PORT", "8081")
	if err != nil {
		return Config{}, err
	}
	name := setting("POSTGRES_DB", "paddling")
	database := url.URL{
		Scheme:  "postgres",
		Host:    net.JoinHostPort(setting("POSTGRES_HOST", "localhost"), dbPort),
		User:    url.UserPassword(setting("POSTGRES_USER", "paddling"), setting("POSTGRES_PASSWORD", "change-me")),
		Path:    "/" + name,
		RawPath: "/" + url.PathEscape(name),
	}
	return Config{
		DatabaseURL:   database.String(),
		ListenAddress: net.JoinHostPort(setting("SERVER_ADDRESS", "127.0.0.1"), listenPort),
		StaticDir:     setting("STATIC_DIR", "../app/src/main/resources/static"),
		APIKey:        os.Getenv("API_KEY"),
		JWTSecret:     os.Getenv("JWT_SECRET"),
		AdminUsername: setting("ADMIN_USERNAME", "admin"),
		AdminPassword: os.Getenv("ADMIN_PASSWORD"),
	}, nil
}

func setting(name, fallback string) string {
	if v, ok := os.LookupEnv(name); ok {
		return v
	}
	return fallback
}

func port(name, fallback string) (string, error) {
	n, err := strconv.ParseUint(setting(name, fallback), 10, 16)
	if err != nil || n == 0 {
		return "", fmt.Errorf("%s must be a port number between 1 and 65535", name)
	}
	return strconv.FormatUint(n, 10), nil
}
