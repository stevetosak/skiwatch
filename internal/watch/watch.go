// Package watch holds what a watch is: one trip that people follow, with its
// days, and the rules that depend on the time of day.
package watch

import (
	"time"
	_ "time/tzdata" // the zone below is then there on every machine
)

// DataIsOldAfter is how long a report stays fresh. The runs are 12 hours
// apart, so this is one missed run and two hours.
const DataIsOldAfter = 14 * time.Hour

// Zone is the time zone of every watch: its days begin and end there, and the
// page shows its times there.
var Zone = mustLoadZone("Europe/Skopje")

// Watch is one trip that people follow at /w/<slug>. The days are written as
// 2027-01-01, so comparing two of them as text compares the dates.
type Watch struct {
	ID       int64
	Slug     string
	Title    string
	StartsOn string
	EndsOn   string
}

// IsOver says whether the last day of the trip has passed.
func (w Watch) IsOver(now time.Time) bool {
	return Day(now) > w.EndsOn
}

// DaysLeft returns the days of the trip that have not passed: all of them
// before the trip, and none after it.
func (w Watch) DaysLeft(now time.Time) []string {
	today := Day(now)
	var days []string
	day, err := time.Parse(time.DateOnly, w.StartsOn)
	if err != nil {
		return nil
	}
	for ; day.Format(time.DateOnly) <= w.EndsOn; day = day.AddDate(0, 0, 1) {
		if date := day.Format(time.DateOnly); date >= today {
			days = append(days, date)
		}
	}
	return days
}

// Day returns the date at the given time in the watch's zone.
func Day(at time.Time) string {
	return at.In(Zone).Format(time.DateOnly)
}

func mustLoadZone(name string) *time.Location {
	zone, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return zone
}
