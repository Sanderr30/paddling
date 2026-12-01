package app

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/Sanderr30/paddling/backend/internal/config"
	"github.com/Sanderr30/paddling/backend/internal/repository/sqlc"
	"github.com/jackc/pgx/v5/pgxpool"
)

func Run(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	startup, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	db, err := pgxpool.New(startup, cfg.DatabaseURL)
	if err != nil {
		return errors.New("invalid PostgreSQL connection configuration")
	}
	defer db.Close()
	queries := sqlc.New(db)
	access, err := newAuth(queries, cfg.APIKey, cfg.JWTSecret)
	if err != nil {
		return err
	}
	if err := db.Ping(startup); err != nil {
		return errors.New("cannot connect to PostgreSQL")
	}
	if err := access.Bootstrap(startup, cfg.AdminUsername, cfg.AdminPassword); err != nil {
		return errors.New("cannot initialize admin account: check database migrations and ADMIN_USERNAME/ADMIN_PASSWORD")
	}
	cancel()
	static, err := os.OpenRoot(cfg.StaticDir)
	if err != nil {
		return fmt.Errorf("open frontend directory: %w", err)
	}
	defer static.Close()
	if index, err := static.Stat("index.html"); err != nil || !index.Mode().IsRegular() {
		return errors.New("frontend index.html is missing in STATIC_DIR")
	}

	ln, err := net.Listen("tcp", cfg.ListenAddress)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	srv := &http.Server{Handler: newHandler(queries, access, static), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second}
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
