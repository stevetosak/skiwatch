// Package server answers skiwatch's HTTP requests.
package server

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/stevetosak/skiwatch/internal/store"
	"github.com/stevetosak/skiwatch/internal/views"
)

// readyTimeout keeps the readiness answer inside the probe's own timeout.
const readyTimeout = 2 * time.Second

// Deps is what the handlers need from the rest of the service.
type Deps struct {
	// Ready says whether the database answers.
	Ready func(context.Context) error
	Store store.Store
	Now   func() time.Time
	Log   *slog.Logger
}

// New returns the handler of every public route.
func New(d Deps) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health/live", live)
	mux.HandleFunc("GET /health", d.health)
	mux.HandleFunc("POST /api/watches/{slug}/reports", d.postReport)
	mux.HandleFunc("GET /w/{slug}", d.watchPage)
	mux.Handle("GET /static/", views.Static())
	mux.HandleFunc("GET /", d.notFound)
	return withHeaders(mux)
}

// live is the liveness probe: it answers while the process runs and checks
// nothing else, because a failure here restarts the pod.
func live(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
}

// health is the readiness probe: a failure takes the pod out of the Service
// until the database answers again.
func (d Deps) health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), readyTimeout)
	defer cancel()
	if err := d.Ready(ctx); err != nil {
		d.Log.Error("not ready", "error", err)
		http.Error(w, "the database does not answer", http.StatusServiceUnavailable)
		return
	}
	w.WriteHeader(http.StatusOK)
}

// fail answers a fault of ours. The cause goes to the log only.
func (d Deps) fail(w http.ResponseWriter, r *http.Request, err error) {
	d.Log.Error("request failed", "method", r.Method, "path", r.URL.Path, "error", err)
	http.Error(w, "skiwatch has a fault; try again later", http.StatusInternalServerError)
}
