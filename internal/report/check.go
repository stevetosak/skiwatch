package report

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/stevetosak/skiwatch/internal/watch"
)

// The reporter's clock may be this far from ours. A report that is older was
// not made in this run.
const (
	clockAhead = 10 * time.Minute
	clockAgo   = 12 * time.Hour
)

// maxRunID keeps a run's id a name, not a text.
const maxRunID = 100

// Faults is everything that is wrong with a report. The reporter reads it and
// repairs the report, so each line names the field and what belongs there.
type Faults []string

func (f Faults) Error() string {
	return strings.Join(f, "\n")
}

// Read decodes a posted report for a watch and checks it. A report that is not
// good gives Faults as its error.
func Read(body []byte, w watch.Watch, now time.Time) (Report, error) {
	report, err := decode(body)
	if err != nil {
		return Report{}, Faults{err.Error()}
	}
	c := checker{report: report}
	c.checkRun(now)
	c.checkSources()
	c.checkResorts()
	c.checkForecast()
	c.checkAlerts()
	c.checkPicks(w.DaysLeft(now))
	if len(c.faults) > 0 {
		return Report{}, c.faults
	}
	return report, nil
}

// decode reads exactly one JSON object. A field that a report does not have is
// a fault: a misspelled one would otherwise be lost without a word.
func decode(body []byte) (Report, error) {
	var report Report
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&report); err != nil {
		return Report{}, fmt.Errorf("the body is not a %s report: %w", Schema, err)
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return Report{}, errors.New("the body holds more than one JSON object")
	}
	if bytes.Contains(body, []byte(`\u0000`)) {
		return Report{}, errors.New(`the body holds the character \u0000, which cannot be stored`)
	}
	return report, nil
}

// checker collects the faults of one report.
type checker struct {
	report Report
	faults Faults
}

func (c *checker) fault(format string, args ...any) {
	c.faults = append(c.faults, fmt.Sprintf(format, args...))
}

func (c *checker) checkRun(now time.Time) {
	r := c.report
	if r.Schema != Schema {
		c.fault("schema: %q, want %q", r.Schema, Schema)
	}
	c.text("run_id", r.RunID)
	if len(r.RunID) > maxRunID {
		c.fault("run_id: longer than %d characters", maxRunID)
	}
	c.text("headline", r.Headline)
	if r.GeneratedAt.After(now.Add(clockAhead)) || r.GeneratedAt.Before(now.Add(-clockAgo)) {
		c.fault("generated_at: %s, want the time of this run; it is %s now",
			r.GeneratedAt.Format(time.RFC3339), now.UTC().Format(time.RFC3339))
	}
}

func (c *checker) checkSources() {
	if len(c.report.Sources) == 0 {
		c.fault("sources: none, want at least one")
	}
	seen := map[string]bool{}
	for i, source := range c.report.Sources {
		at := fmt.Sprintf("sources[%d]", i)
		c.newID(at+".id", source.ID, seen)
		c.text(at+".title", source.Title)
		c.webAddress(at+".url", source.URL)
		c.day(at+".date", source.Date)
		oneOf(c, at+".kind", source.Kind, Official, Media, Unverified)
	}
}

func (c *checker) checkResorts() {
	if len(c.report.Resorts) == 0 {
		c.fault("resorts: none, want at least one")
	}
	seen := map[string]bool{}
	for i, resort := range c.report.Resorts {
		at := fmt.Sprintf("resorts[%d]", i)
		c.newID(at+".id", resort.ID, seen)
		c.text(at+".name", resort.Name)
		c.text(at+".summary", resort.Summary)
		oneOf(c, at+".status", resort.Status, Open, Partial, Closed, Unknown)
		share(c, at+".lifts", resort.Lifts.Open, resort.Lifts.Total)
		share(c, at+".runs_km", resort.RunsKM.Open, resort.RunsKM.Total)
		notNegative(c, at+".snow_cm.base", resort.SnowCM.Base)
		notNegative(c, at+".snow_cm.upper", resort.SnowCM.Upper)
		if resort.LastSnowfall != nil {
			c.day(at+".last_snowfall", *resort.LastSnowfall)
		}
		for j, item := range resort.Items {
			c.checkItem(fmt.Sprintf("%s.items[%d]", at, j), item)
		}
	}
}

func (c *checker) checkItem(at string, item Item) {
	c.text(at+".text", item.Text)
	c.day(at+".date", item.Date)
	oneOf(c, at+".reliability", item.Reliability, Official, Media, Unverified)
	c.knownSource(at+".source_id", item.SourceID)
	if item.ConflictsWith != nil {
		c.knownSource(at+".conflicts_with", *item.ConflictsWith)
	}
}

func (c *checker) checkForecast() {
	for i, forecast := range c.report.Forecast {
		at := fmt.Sprintf("forecast[%d]", i)
		c.text(at+".text", forecast.Text)
		c.day(at+".from", forecast.From)
		c.day(at+".to", forecast.To)
		if forecast.To < forecast.From {
			c.fault("%s.to: %s is before from, %s", at, forecast.To, forecast.From)
		}
		for j, id := range forecast.Resorts {
			c.knownResort(fmt.Sprintf("%s.resorts[%d]", at, j), id)
		}
		if line := forecast.SnowLineM; line != nil && (line[0] < 0 || line[1] < line[0]) {
			c.fault("%s.snow_line_m: %v, want the lowest and then the highest, in metres", at, *line)
		}
	}
}

func (c *checker) checkAlerts() {
	for i, alert := range c.report.Alerts {
		at := fmt.Sprintf("alerts[%d]", i)
		c.text(at+".text", alert.Text)
		c.knownSource(at+".source_id", alert.SourceID)
	}
}

// checkPicks wants one pick for each day of the trip that is left.
func (c *checker) checkPicks(daysLeft []string) {
	picked := map[string]bool{}
	for i, pick := range c.report.Picks {
		at := fmt.Sprintf("picks[%d]", i)
		if !slices.Contains(daysLeft, pick.Date) {
			c.fault("%s.date: %q is no day that is left of the trip, want one of %s",
				at, pick.Date, strings.Join(daysLeft, ", "))
		}
		if picked[pick.Date] {
			c.fault("%s.date: a second pick for %s", at, pick.Date)
		}
		picked[pick.Date] = true
		c.text(at+".reason", pick.Reason)
		oneOf(c, at+".confidence", pick.Confidence, Low, Medium, High)
		if pick.ResortID != nil {
			c.knownResort(at+".resort_id", *pick.ResortID)
		}
	}
	for _, day := range daysLeft {
		if !picked[day] {
			c.fault("picks: none for %s", day)
		}
	}
}

func (c *checker) text(at, value string) {
	if strings.TrimSpace(value) == "" {
		c.fault("%s: empty", at)
	}
}

func (c *checker) newID(at, id string, seen map[string]bool) {
	c.text(at, id)
	if seen[id] {
		c.fault("%s: %q is there twice", at, id)
	}
	seen[id] = true
}

func (c *checker) day(at, value string) {
	if _, err := time.Parse(time.DateOnly, value); err != nil {
		c.fault("%s: %q, want a date such as 2027-01-01", at, value)
	}
}

func (c *checker) webAddress(at, value string) {
	address, err := url.Parse(value)
	if err != nil || address.Host == "" || (address.Scheme != "https" && address.Scheme != "http") {
		c.fault("%s: %q, want an address that begins with https://", at, value)
	}
}

func (c *checker) knownSource(at, id string) {
	if _, ok := c.report.Source(id); !ok {
		c.fault("%s: no source has the id %q", at, id)
	}
}

func (c *checker) knownResort(at, id string) {
	known := slices.ContainsFunc(c.report.Resorts, func(r Resort) bool { return r.ID == id })
	if !known {
		c.fault("%s: no resort has the id %q", at, id)
	}
}

func oneOf[T ~string](c *checker, at string, value T, allowed ...T) {
	if !slices.Contains(allowed, value) {
		c.fault("%s: %q, want one of %q", at, value, allowed)
	}
}

func notNegative[N int | float64](c *checker, at string, value *N) {
	if value != nil && *value < 0 {
		c.fault("%s: %v is below 0", at, *value)
	}
}

// share checks a part and its whole, such as the open lifts of all lifts.
func share[N int | float64](c *checker, at string, part, whole *N) {
	notNegative(c, at+".open", part)
	notNegative(c, at+".total", whole)
	if part != nil && whole != nil && *part > *whole {
		c.fault("%s: %v open of %v", at, *part, *whole)
	}
}
