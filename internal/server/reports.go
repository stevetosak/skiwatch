package server

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/stevetosak/skiwatch/internal/report"
	"github.com/stevetosak/skiwatch/internal/store"
)

// maxReportBytes is far above a real report, which has some 10 KB.
const maxReportBytes = 1 << 20

// postReport takes a report from the reporter whose token the request carries.
// Each answer is plain text that tells the reporter what to do next.
//
//	201  stored
//	200  this run was stored before; nothing changed
//	401  no token, or not one of this watch
//	409  the trip is over
//	413  the body is too large
//	422  the report is not good; one fault per line
func (d Deps) postReport(w http.ResponseWriter, r *http.Request) {
	reporter, err := d.reporterOf(r)
	if errors.Is(err, store.ErrNotFound) {
		w.Header().Set("WWW-Authenticate", "Bearer")
		http.Error(w, "the token is not one of a reporter of this watch", http.StatusUnauthorized)
		return
	}
	if err != nil {
		d.fail(w, r, err)
		return
	}
	now := d.Now()
	if reporter.Watch.IsOver(now) {
		http.Error(w, "the trip ended on "+reporter.Watch.EndsOn+"; this watch takes no more reports",
			http.StatusConflict)
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxReportBytes))
	if err != nil {
		refuseBody(w, err)
		return
	}
	posted, err := report.Read(body, reporter.Watch, now)
	if err != nil {
		d.Log.Warn("report refused", "watch", reporter.Watch.Slug, "faults", err.Error())
		http.Error(w, err.Error(), http.StatusUnprocessableEntity)
		return
	}
	isNew, err := d.Store.AddReport(r.Context(), reporter, posted, now)
	if err != nil {
		d.fail(w, r, err)
		return
	}
	if !isNew {
		fmt.Fprintf(w, "run %s was stored before; nothing changed\n", posted.RunID)
		return
	}
	d.Log.Info("report stored", "watch", reporter.Watch.Slug, "run", posted.RunID)
	w.WriteHeader(http.StatusCreated)
	fmt.Fprintf(w, "run %s is stored\n", posted.RunID)
}

// reporterOf finds the reporter by the token in the Authorization header.
func (d Deps) reporterOf(r *http.Request) (store.Reporter, error) {
	token, found := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !found || token == "" {
		return store.Reporter{}, store.ErrNotFound
	}
	return d.Store.Reporter(r.Context(), r.PathValue("slug"), token)
}

func refuseBody(w http.ResponseWriter, err error) {
	if tooLarge, ok := errors.AsType[*http.MaxBytesError](err); ok {
		http.Error(w, fmt.Sprintf("the body is larger than %d bytes", tooLarge.Limit),
			http.StatusRequestEntityTooLarge)
		return
	}
	http.Error(w, "the body did not arrive whole", http.StatusBadRequest)
}
