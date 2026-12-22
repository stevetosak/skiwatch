// Package report holds the report that a reporter posts: its fields
// (report.go), the check of a new one (check.go) and what changed between two
// of them (compare.go).
package report

import "time"

// Schema is the version of the report's fields. A report names it, so a later
// version can be told from this one.
const Schema = "report.v1"

// Report is one run of a reporter, as JSON. A pointer is a value that can be
// unknown: null then, never 0. Every day is written as 2027-01-01.
type Report struct {
	Schema      string     `json:"schema"`
	RunID       string     `json:"run_id"`
	GeneratedAt time.Time  `json:"generated_at"`
	Headline    string     `json:"headline"`
	Resorts     []Resort   `json:"resorts"`
	Forecast    []Forecast `json:"forecast"`
	Alerts      []Alert    `json:"alerts"`
	Picks       []Pick     `json:"picks"`
	Gaps        []string   `json:"gaps"`
	Sources     []Source   `json:"sources"`
}

// Resort is the state of one ski resort.
type Resort struct {
	ID           string     `json:"id"`
	Name         string     `json:"name"`
	Status       Status     `json:"status"`
	Lifts        Lifts      `json:"lifts"`
	RunsKM       Kilometres `json:"runs_km"`
	SnowCM       Snow       `json:"snow_cm"`
	LastSnowfall *string    `json:"last_snowfall"`
	Summary      string     `json:"summary"`
	Items        []Item     `json:"items"`
}

// Status says whether a resort can be skied. Unknown is missing data.
type Status string

const (
	Open    Status = "open"
	Partial Status = "partial"
	Closed  Status = "closed"
	Unknown Status = "unknown"
)

// Lifts counts the lifts that run.
type Lifts struct {
	Open  *int `json:"open"`
	Total *int `json:"total"`
}

// Kilometres is the length of the runs.
type Kilometres struct {
	Open  *float64 `json:"open"`
	Total *float64 `json:"total"`
}

// Snow is the depth at the bottom and at the top of the resort.
type Snow struct {
	Base  *int `json:"base"`
	Upper *int `json:"upper"`
}

// Item is one thing that a source says about a resort. ConflictsWith names
// the source that says otherwise.
type Item struct {
	Text          string      `json:"text"`
	SourceID      string      `json:"source_id"`
	Date          string      `json:"date"`
	Reliability   Reliability `json:"reliability"`
	ConflictsWith *string     `json:"conflicts_with"`
}

// Reliability says how far to trust a source.
type Reliability string

const (
	Official   Reliability = "official"
	Media      Reliability = "media"
	Unverified Reliability = "unverified"
)

// Forecast is the weather of a few days at some of the resorts. SnowLineM is
// the lowest and the highest snow line, in metres.
type Forecast struct {
	From      string   `json:"from"`
	To        string   `json:"to"`
	Resorts   []string `json:"resorts"`
	SnowLineM *[2]int  `json:"snow_line_m"`
	Text      string   `json:"text"`
}

// Alert is a warning for the trip, such as a closed road or a long wait at the
// border.
type Alert struct {
	Text     string `json:"text"`
	SourceID string `json:"source_id"`
}

// Pick is the resort to go to on one day of the trip. Without a resort, none
// of them is worth it on that day.
type Pick struct {
	Date       string     `json:"date"`
	ResortID   *string    `json:"resort_id"`
	Confidence Confidence `json:"confidence"`
	Reason     string     `json:"reason"`
}

// Confidence says how sure a pick is.
type Confidence string

const (
	Low    Confidence = "low"
	Medium Confidence = "medium"
	High   Confidence = "high"
)

// Source is where an item or an alert comes from.
type Source struct {
	ID    string      `json:"id"`
	Title string      `json:"title"`
	URL   string      `json:"url"`
	Date  string      `json:"date"`
	Kind  Reliability `json:"kind"`
}

// ResortName returns the name of the resort with this id, or "" when the
// report has none.
func (r Report) ResortName(id string) string {
	for _, resort := range r.Resorts {
		if resort.ID == id {
			return resort.Name
		}
	}
	return ""
}

// PickedResort returns the name of the picked resort, or "" when no resort is
// worth it on that day.
func (r Report) PickedResort(pick Pick) string {
	if pick.ResortID == nil {
		return ""
	}
	return r.ResortName(*pick.ResortID)
}

// Source returns the source with this id.
func (r Report) Source(id string) (Source, bool) {
	for _, source := range r.Sources {
		if source.ID == id {
			return source, true
		}
	}
	return Source{}, false
}
