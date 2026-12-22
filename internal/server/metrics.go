package server

import (
	"bytes"
	"fmt"
	"net/http"
)

// lastReportMetric is what the alert for a missing report reads. A watch
// without a report counts from the time it was made, so a first report that
// never comes is noticed too. A watch whose trip is over has no line, which
// ends its alert.
const lastReportMetric = "skiwatch_last_report_timestamp_seconds"

// NewMetrics returns the handler of GET /metrics. It lists every watch, and a
// watch is open to anyone who knows its address, so it belongs on a port that
// the public route does not reach.
func NewMetrics(d Deps) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /metrics", d.metrics)
	return mux
}

// metrics writes Prometheus' text format. A slug holds only letters, digits
// and hyphens, so a label needs no escaping.
func (d Deps) metrics(w http.ResponseWriter, r *http.Request) {
	last, err := d.Store.LastReports(r.Context())
	if err != nil {
		d.fail(w, r, err)
		return
	}
	var body bytes.Buffer
	fmt.Fprintf(&body, "# HELP %s When the last good report of a watch arrived, or when the watch was made.\n", lastReportMetric)
	fmt.Fprintf(&body, "# TYPE %s gauge\n", lastReportMetric)
	for _, report := range last {
		if !report.Watch.IsOver(d.Now()) {
			fmt.Fprintf(&body, "%s{watch=%q} %d\n", lastReportMetric, report.Watch.Slug, report.At.Unix())
		}
	}
	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	_, _ = body.WriteTo(w)
}
