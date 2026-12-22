// Package views renders skiwatch's pages: the templates (*.templ, turned into
// Go by scripts/db.sh gen), how their values are written (format.go), and the
// style sheet and script in static/.
package views

import (
	"time"

	"github.com/stevetosak/skiwatch/internal/report"
	"github.com/stevetosak/skiwatch/internal/store"
	"github.com/stevetosak/skiwatch/internal/watch"
)

// WatchPage is everything that the page of a watch shows.
type WatchPage struct {
	Watch watch.Watch
	Now   time.Time
	// Latest is nil while the watch has no report, and Previous while it has
	// only one.
	Latest   *store.StoredReport
	Previous *store.StoredReport
}

// NewWatchPage takes the latest reports of a watch, the newest first.
func NewWatchPage(w watch.Watch, latest []store.StoredReport, now time.Time) WatchPage {
	page := WatchPage{Watch: w, Now: now}
	if len(latest) > 0 {
		page.Latest = &latest[0]
	}
	if len(latest) > 1 {
		page.Previous = &latest[1]
	}
	return page
}

// IsOver says that the trip has ended, so the page shows its last report.
func (p WatchPage) IsOver() bool {
	return p.Watch.IsOver(p.Now)
}

// IsOld says that a report is missing. After the trip none is expected.
func (p WatchPage) IsOld() bool {
	return !p.IsOver() && p.Latest != nil && p.Now.Sub(p.Latest.ReceivedAt) >= watch.DataIsOldAfter
}

// Changes is what the latest report changed since the previous one.
func (p WatchPage) Changes() report.Changes {
	return report.Compare(p.Previous.Report, p.Latest.Report)
}
