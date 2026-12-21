package server_test

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stevetosak/skiwatch/internal/server"
)

func TestHealth(t *testing.T) {
	up := func(context.Context) error { return nil }
	down := func(context.Context) error { return errors.New("connection refused") }
	for _, tc := range []struct {
		name  string
		path  string
		ready func(context.Context) error
		want  int
	}{
		{"live with the database", "/health/live", up, http.StatusOK},
		{"live without the database", "/health/live", down, http.StatusOK},
		{"ready with the database", "/health", up, http.StatusOK},
		{"not ready without the database", "/health", down, http.StatusServiceUnavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			handler := server.New(server.Deps{Ready: tc.ready, Log: slog.New(slog.DiscardHandler)})
			got := httptest.NewRecorder()
			handler.ServeHTTP(got, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if got.Code != tc.want {
				t.Errorf("GET %s: %d, want %d", tc.path, got.Code, tc.want)
			}
		})
	}
}
