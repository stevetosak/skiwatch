package report_test

import (
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/stevetosak/skiwatch/internal/report"
	"github.com/stevetosak/skiwatch/internal/watch"
)

var (
	trip = watch.Watch{StartsOn: "2027-01-01", EndsOn: "2027-01-03"}
	// firstRun and secondRun are minutes after the two samples were made.
	firstRun  = time.Date(2026, 12, 21, 18, 30, 0, 0, time.UTC)
	secondRun = time.Date(2026, 12, 22, 6, 30, 0, 0, time.UTC)
)

func sample(t *testing.T, name string) string {
	t.Helper()
	body, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}

func read(t *testing.T, name string, now time.Time) report.Report {
	t.Helper()
	r, err := report.Read([]byte(sample(t, name)), trip, now)
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return r
}

// Each case breaks one thing in the good sample. The fault has to name it.
func TestReadNamesTheFault(t *testing.T) {
	good := sample(t, "first.json")
	for _, tc := range []struct {
		name     string
		old, new string
		want     string
	}{
		{"another schema", `"report.v1"`, `"report.v2"`, `schema: "report.v2"`},
		{"no run id", `"2026-12-21T19:17+01:00"`, `""`, "run_id: empty"},
		{"a report of yesterday", `"2026-12-21T18:20:11Z"`, `"2026-12-20T18:20:11Z"`, "generated_at: 2026-12-20T18:20:11Z"},
		{"a report of tomorrow", `"2026-12-21T18:20:11Z"`, `"2026-12-22T18:20:11Z"`, "generated_at: 2026-12-22T18:20:11Z"},
		{"a misspelled field", `"summary": "Baby`, `"sumary": "Baby`, `unknown field "sumary"`},
		{"a number as text", `"total": 5 `, `"total": "5" `, "the body is not a report.v1 report"},
		{"a status that does not exist", `"status": "closed"`, `"status": "shut"`, `resorts[2].status: "shut", want one of ["open" "partial" "closed" "unknown"]`},
		{"more lifts open than there are", `"open": 1, "total": 5`, `"open": 6, "total": 5`, "resorts[0].lifts: 6 open of 5"},
		{"a depth below zero", `"base": 15`, `"base": -15`, "resorts[0].snow_cm.base: -15 is below 0"},
		{"two resorts with one id", `"id": "seli"`, `"id": "pigadia"`, `resorts[2].id: "pigadia" is there twice`},
		{"a date in words", `"last_snowfall": "2026-12-13"`, `"last_snowfall": "13 December"`, `resorts[0].last_snowfall: "13 December"`},
		{"an item of no source", `"source_id": "inveria-1219"`, `"source_id": "inveria"`, `resorts[2].items[0].source_id: no source has the id "inveria"`},
		{"a conflict with no source", `"conflicts_with": "fouit-1218"`, `"conflicts_with": "fouit"`, `resorts[0].items[0].conflicts_with: no source has the id "fouit"`},
		{"a forecast that ends first", `"to": "2026-12-24"`, `"to": "2026-12-20"`, "forecast[1].to: 2026-12-20 is before from"},
		{"a snow line upside down", `[1600, 2000]`, `[2000, 1600]`, "forecast[0].snow_line_m: [2000 1600]"},
		{"a day outside the trip", `"date": "2027-01-03"`, `"date": "2027-01-04"`, `picks[2].date: "2027-01-04" is no day that is left`},
		{"a day without a pick", `"date": "2027-01-03"`, `"date": "2027-01-04"`, "picks: none for 2027-01-03"},
		{"two picks for one day", `"date": "2027-01-02"`, `"date": "2027-01-01"`, "picks[1].date: a second pick for 2027-01-01"},
		{"a pick of no resort", `"resort_id": "pigadia", "confidence": "low", "reason": "The`, `"resort_id": "vigla", "confidence": "low", "reason": "The`, `picks[0].resort_id: no resort has the id "vigla"`},
		{"a link that runs a script", `"https://www.snowreport.gr"`, `"javascript:alert(1)"`, `sources[0].url: "javascript:alert(1)"`},
		{"a character PostgreSQL refuses", "Baby lifts", `Baby\u0000lifts`, `the character \u0000`},
		{"two objects", "{\n  \"schema\"", "{} {\n  \"schema\"", "more than one JSON object"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if !strings.Contains(good, tc.old) {
				t.Fatalf("the sample does not hold %q", tc.old)
			}
			body := strings.Replace(good, tc.old, tc.new, 1)
			_, err := report.Read([]byte(body), trip, firstRun)
			if _, ok := errors.AsType[report.Faults](err); !ok {
				t.Fatalf("error %v, want faults", err)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("faults:\n%v\nwant one with %q", err, tc.want)
			}
		})
	}
}

func TestReadNamesEveryFault(t *testing.T) {
	body := strings.NewReplacer(`"closed"`, `"shut"`, `"base": 15`, `"base": -1`).
		Replace(sample(t, "first.json"))
	_, err := report.Read([]byte(body), trip, firstRun)
	if faults, _ := errors.AsType[report.Faults](err); len(faults) != 2 {
		t.Errorf("faults: %v, want 2", err)
	}
}

func TestCompareTheSamples(t *testing.T) {
	first, second := read(t, "first.json", firstRun), read(t, "second.json", secondRun)
	// Kaimaktsalan's status is unknown in the second one, so it is not here.
	want := report.Changes{
		Statuses: []report.StatusChange{{Resort: "Seli", Before: report.Closed, After: report.Partial}},
		Picks: []report.PickChange{
			{Date: "2027-01-02", Before: "3-5 Pigadia", After: "Seli"},
			{Date: "2027-01-03", Before: "", After: "Voras–Kaimaktsalan"},
		},
	}
	if got := report.Compare(first, second); !reflect.DeepEqual(got, want) {
		t.Errorf("changes:\n%+v\nwant\n%+v", got, want)
	}
	if got := report.Compare(second, second); !got.None() {
		t.Errorf("a report changed from itself: %+v", got)
	}
}

func TestMissingDataIsNoChange(t *testing.T) {
	resort := func(id string, status report.Status) report.Resort {
		return report.Resort{ID: id, Name: id, Status: status}
	}
	seli := "seli"
	for _, tc := range []struct {
		name          string
		before, after report.Report
	}{
		{"unknown becomes open",
			report.Report{Resorts: []report.Resort{resort("seli", report.Unknown)}},
			report.Report{Resorts: []report.Resort{resort("seli", report.Open)}}},
		{"a resort that was not there",
			report.Report{},
			report.Report{Resorts: []report.Resort{resort("seli", report.Open)}}},
		{"a day that has passed",
			report.Report{Picks: []report.Pick{{Date: "2027-01-01", ResortID: &seli}, {Date: "2027-01-02"}}},
			report.Report{Picks: []report.Pick{{Date: "2027-01-02"}}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := report.Compare(tc.before, tc.after); !got.None() {
				t.Errorf("changes: %+v, want none", got)
			}
		})
	}
}
