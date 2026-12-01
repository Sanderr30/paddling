package app

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/Sanderr30/paddling/backend/internal/auth"
	"github.com/Sanderr30/paddling/backend/internal/images"
	"github.com/Sanderr30/paddling/backend/internal/news"
	"github.com/Sanderr30/paddling/backend/internal/sources"
	"github.com/jackc/pgx/v5/pgxpool"
)

func setting(name, fallback string) string {
	if v, ok := os.LookupEnv(name); ok {
		return v
	}
	return fallback
}

func port(name, fallback string) (string, error) {
	value := setting(name, fallback)
	n, err := strconv.ParseUint(value, 10, 16)
	if err != nil || n == 0 {
		return "", fmt.Errorf("%s must be a port number between 1 and 65535", name)
	}
	return strconv.FormatUint(n, 10), nil
}

func databaseURL(port string) string {
	name := setting("POSTGRES_DB", "paddling")
	u := url.URL{Scheme: "postgres", Host: net.JoinHostPort(setting("POSTGRES_HOST", "localhost"), port),
		User: url.UserPassword(setting("POSTGRES_USER", "paddling"), setting("POSTGRES_PASSWORD", "change-me")),
		Path: "/" + name, RawPath: "/" + url.PathEscape(name)}
	return u.String()
}

func Run(ctx context.Context) error {
	dbPort, err := port("POSTGRES_PORT", "5432")
	if err != nil {
		return err
	}
	listenPort, err := port("SERVER_PORT", "8081")
	if err != nil {
		return err
	}
	startup, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	db, err := pgxpool.New(startup, databaseURL(dbPort))
	if err != nil {
		return errors.New("invalid PostgreSQL connection configuration")
	}
	defer db.Close()
	access, err := auth.New(db, os.Getenv("API_KEY"), os.Getenv("JWT_SECRET"))
	if err != nil {
		return err
	}
	if err := db.Ping(startup); err != nil {
		return errors.New("cannot connect to PostgreSQL")
	}
	if err := access.Bootstrap(startup, setting("ADMIN_USERNAME", "admin"), os.Getenv("ADMIN_PASSWORD")); err != nil {
		return errors.New("cannot initialize admin account: check database migrations and ADMIN_USERNAME/ADMIN_PASSWORD")
	}
	cancel()
	static, err := os.OpenRoot(setting("STATIC_DIR", "../app/src/main/resources/static"))
	if err != nil {
		return fmt.Errorf("open frontend directory: %w", err)
	}
	defer static.Close()
	if index, err := static.Stat("index.html"); err != nil || !index.Mode().IsRegular() {
		return errors.New("frontend index.html is missing in STATIC_DIR")
	}

	ln, err := net.Listen("tcp", net.JoinHostPort(setting("SERVER_ADDRESS", "127.0.0.1"), listenPort))
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	srv := &http.Server{Handler: newHandler(db, access, static), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second}
	log.Printf("Paddling listening on %s", ln.Addr())
	done := make(chan error, 1)
	go func() { done <- srv.Serve(ln) }()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		shutdown, stop := context.WithTimeout(context.Background(), 15*time.Second)
		defer stop()
		if err := srv.Shutdown(shutdown); err != nil {
			_ = srv.Close()
			return fmt.Errorf("shut down HTTP server: %w", err)
		}
		return nil
	}
}

func newHandler(db *pgxpool.Pool, access *auth.Auth, static *os.Root) http.Handler {
	api := http.NewServeMux()
	api.HandleFunc("POST /api/auth/login", access.Login)
	news.Register(api, db, access.Admin, access.Service)
	sources.Register(api, db, access.Admin)
	images.Register(api, db)
	root := http.NewServeMux()
	root.Handle("/api/", api)
	root.Handle("/api", api)
	frontend := http.NewServeMux()
	frontend.HandleFunc("GET /", serveStatic(static))
	root.Handle("/", frontend)
	return root
}

func serveStatic(root *os.Root) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, "/")
		if name == "" || name == "admin" {
			name = "index.html"
		}
		if !fs.ValidPath(name) {
			http.NotFound(w, r)
			return
		}
		f, err := root.Open(name)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		defer f.Close()
		stat, err := f.Stat()
		if err != nil || !stat.Mode().IsRegular() {
			http.NotFound(w, r)
			return
		}
		http.ServeContent(w, r, stat.Name(), stat.ModTime(), f)
	}
}
