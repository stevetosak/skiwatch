// Package server answers skiwatch's HTTP requests.
package server

import (
	"context"
	"log/slog"
	"net/http"
	"time"
)

// readyTimeout keeps the readiness answer inside the probe's own timeout.
const readyTimeout = 2 * time.Second

// Deps is what the handlers need from the rest of the service.
type Deps struct {
	// Ready says whether the database answers.
	Ready func(context.Context) error
	Log   *slog.Logger
}

// New returns the handler of every route.
func New(d Deps) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health/live", live)
	mux.HandleFunc("GET /health", d.health)
	return mux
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
