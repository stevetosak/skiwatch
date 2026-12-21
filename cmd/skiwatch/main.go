// Command skiwatch runs the skiwatch service.
//
//	skiwatch migrate  apply the database migrations at DATABASE_URL
//	skiwatch serve    answer HTTP requests at ADDR (default :8080)
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/stevetosak/skiwatch/db"
	"github.com/stevetosak/skiwatch/internal/server"
)

const usage = "usage: skiwatch migrate|serve"

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx, os.Args[1:])
	stop()
	if err != nil {
		fmt.Fprintln(os.Stderr, "skiwatch:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	if len(args) != 1 {
		return errors.New(usage)
	}
	switch args[0] {
	case "migrate":
		return migrate(ctx)
	case "serve":
		return serve(ctx)
	default:
		return errors.New(usage)
	}
}

func openFromEnv(ctx context.Context) (*db.DB, error) {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		return nil, errors.New("DATABASE_URL is not set")
	}
	return db.Open(ctx, url)
}

func migrate(ctx context.Context) error {
	database, err := openFromEnv(ctx)
	if err != nil {
		return err
	}
	defer database.Close()
	applied, err := database.Migrate(ctx)
	for _, line := range applied {
		fmt.Println(line)
	}
	if err == nil && len(applied) == 0 {
		fmt.Println("no migrations to apply")
	}
	return err
}

// serve answers requests until the process is told to stop, then lets the
// requests in flight finish for up to 15 seconds.
func serve(ctx context.Context) error {
	log := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	database, err := openFromEnv(ctx)
	if err != nil {
		return err
	}
	defer database.Close()
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}
	httpServer := &http.Server{
		Addr:              addr,
		Handler:           server.New(server.Deps{Ready: database.Pool.Ping, Log: log}),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	failed := make(chan error, 1)
	go func() {
		log.Info("serving", "addr", addr)
		failed <- httpServer.ListenAndServe()
	}()
	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	log.Info("stopping")
	shutdown, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	return httpServer.Shutdown(shutdown)
}
