package app

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Sanderr30/paddling/backend/internal/config"
	"github.com/Sanderr30/paddling/backend/internal/repository/sqlc"
)

func Run(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	startupCtx, cancelStartup := context.WithTimeout(ctx, 10*time.Second)
	defer cancelStartup()

	pool, err := pgxpool.New(startupCtx, cfg.DatabaseURL)
	if err != nil {
		return errors.New("invalid PostgreSQL connection configuration")
	}
	defer pool.Close()

	queries := sqlc.New(pool)
	access, err := newAuth(queries, cfg.APIKey, cfg.JWTSecret)
	if err != nil {
		return err
	}

	if err := pool.Ping(startupCtx); err != nil {
		return errors.New("cannot connect to PostgreSQL")
	}
	if err := access.Bootstrap(startupCtx, cfg.AdminUsername, cfg.AdminPassword); err != nil {
		return errors.New("cannot initialize admin account: check database migrations and ADMIN_USERNAME/ADMIN_PASSWORD")
	}
	cancelStartup()

	static, err := os.OpenRoot(cfg.StaticDir)
	if err != nil {
		return fmt.Errorf("open frontend directory: %w", err)
	}
	defer static.Close()

	if index, err := static.Stat("index.html"); err != nil || !index.Mode().IsRegular() {
		return errors.New("frontend index.html is missing in STATIC_DIR")
	}

	listener, err := net.Listen("tcp", cfg.ListenAddress)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}

	server := &http.Server{
		Handler:           newHandler(queries, access, static),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Printf("Paddling listening on %s", listener.Addr())

	done := make(chan error, 1)
	go func() {
		done <- server.Serve(listener)
	}()

	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancelShutdown()

		if err := server.Shutdown(shutdownCtx); err != nil {
			_ = server.Close()
			return fmt.Errorf("shut down HTTP server: %w", err)
		}

		return nil
	}
}
