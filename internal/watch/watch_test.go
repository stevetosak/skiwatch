package watch_test

import (
	"slices"
	"testing"
	"time"

	"github.com/stevetosak/skiwatch/internal/watch"
)

// In winter midnight in Skopje is 23:00 UTC.
func TestDaysOfATrip(t *testing.T) {
	trip := watch.Watch{StartsOn: "2027-01-01", EndsOn: "2027-01-03"}
	for _, tc := range []struct {
		name string
		now  string
		left []string
		over bool
	}{
		{"before the trip", "2026-12-22T12:00:00Z", []string{"2027-01-01", "2027-01-02", "2027-01-03"}, false},
		{"the last minute of the first day", "2027-01-01T22:59:00Z", []string{"2027-01-01", "2027-01-02", "2027-01-03"}, false},
		{"the first minute of the second day", "2027-01-01T23:00:00Z", []string{"2027-01-02", "2027-01-03"}, false},
		{"the last minute of the trip", "2027-01-03T22:59:00Z", []string{"2027-01-03"}, false},
		{"after the trip", "2027-01-03T23:00:00Z", nil, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			now, err := time.Parse(time.RFC3339, tc.now)
			if err != nil {
				t.Fatal(err)
			}
			if got := trip.DaysLeft(now); !slices.Equal(got, tc.left) {
				t.Errorf("days left: %v, want %v", got, tc.left)
			}
			if got := trip.IsOver(now); got != tc.over {
				t.Errorf("over: %v, want %v", got, tc.over)
			}
		})
	}
}
