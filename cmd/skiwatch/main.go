// Command skiwatch runs the skiwatch service.
//
//	skiwatch migrate  apply the database migrations at DATABASE_URL
//	skiwatch serve    answer HTTP requests at ADDR (default :8080) and
//	                  Prometheus at METRICS_ADDR (default :9090)
//
//	skiwatch add-watch <slug> <title> <first day> <last day>
//	skiwatch add-reporter <watch> <name>   its token comes on standard input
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
	"github.com/stevetosak/skiwatch/internal/store"
	"github.com/stevetosak/skiwatch/internal/watch"
)

const usage = `usage: skiwatch migrate
       skiwatch serve
       skiwatch add-watch <slug> <title> <first day> <last day>
       skiwatch add-reporter <watch> <name>   (its token on standard input)`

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
	if len(args) == 0 {
		return errors.New(usage)
	}
	command, args := args[0], args[1:]
	switch {
	case command == "migrate" && len(args) == 0:
		return migrate(ctx)
	case command == "serve" && len(args) == 0:
		return serve(ctx)
	case command == "add-watch" && len(args) == 4:
		return addWatch(ctx, watch.Watch{Slug: args[0], Title: args[1], StartsOn: args[2], EndsOn: args[3]})
	case command == "add-reporter" && len(args) == 2:
		return addReporter(ctx, args[0], args[1], os.Stdin)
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
	deps := server.Deps{
		Ready: database.Pool.Ping,
		Store: store.Store{DB: database.SQL},
		Now:   time.Now,
		Log:   log,
	}
	public := newHTTPServer(envOr("ADDR", ":8080"), server.New(deps))
	metrics := newHTTPServer(envOr("METRICS_ADDR", ":9090"), server.NewMetrics(deps))
	failed := make(chan error, 2)
	for _, s := range []*http.Server{public, metrics} {
		go func() {
			log.Info("serving", "addr", s.Addr)
			failed <- s.ListenAndServe()
		}()
	}
	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	log.Info("stopping")
	shutdown, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	return errors.Join(public.Shutdown(shutdown), metrics.Shutdown(shutdown))
}

func newHTTPServer(addr string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
}

func envOr(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}
