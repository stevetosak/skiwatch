package server

import (
	"bytes"
	"errors"
	"net/http"

	"github.com/a-h/templ"

	"github.com/stevetosak/skiwatch/internal/store"
	"github.com/stevetosak/skiwatch/internal/views"
)

// watchPage shows the latest report of a watch and what it changed.
func (d Deps) watchPage(w http.ResponseWriter, r *http.Request) {
	found, err := d.Store.Watch(r.Context(), r.PathValue("slug"))
	if errors.Is(err, store.ErrNotFound) {
		d.notFound(w, r)
		return
	}
	if err != nil {
		d.fail(w, r, err)
		return
	}
	latest, err := d.Store.LatestReports(r.Context(), found.ID)
	if err != nil {
		d.fail(w, r, err)
		return
	}
	d.render(w, r, http.StatusOK, views.Watch(views.NewWatchPage(found, latest, d.Now())))
}

func (d Deps) notFound(w http.ResponseWriter, r *http.Request) {
	d.render(w, r, http.StatusNotFound, views.NotFound())
}

// render writes a page once all of it is made, so a fault never leaves half a
// page.
func (d Deps) render(w http.ResponseWriter, r *http.Request, status int, page templ.Component) {
	var body bytes.Buffer
	if err := page.Render(r.Context(), &body); err != nil {
		d.fail(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(status)
	_, _ = body.WriteTo(w)
}

// withHeaders sets what every answer needs. The pages are open to anyone with
// the link: search engines leave them out, and a source's site does not learn
// the link from a click.
func withHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Robots-Tag", "noindex")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Content-Security-Policy",
			"default-src 'none'; style-src 'self'; script-src 'self'; img-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
		next.ServeHTTP(w, r)
	})
}
