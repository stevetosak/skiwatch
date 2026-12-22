package views

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/stevetosak/skiwatch/internal/report"
	"github.com/stevetosak/skiwatch/internal/watch"
)

// day writes 2027-01-01 as Fri 1 Jan.
func day(date string) string {
	return formatDate(date, "Mon 2 Jan")
}

// days writes the first and the last day of a period, or the one day it has.
func days(from, to string) string {
	if from == to {
		return day(from)
	}
	return day(from) + " to " + day(to)
}

// tripDays writes the days of a trip with the year.
func tripDays(w watch.Watch) string {
	if w.StartsOn == w.EndsOn {
		return formatDate(w.EndsOn, "Mon 2 January 2006")
	}
	return day(w.StartsOn) + " to " + formatDate(w.EndsOn, "Mon 2 Jan 2006")
}

func formatDate(date, layout string) string {
	parsed, err := time.Parse(time.DateOnly, date)
	if err != nil {
		return date
	}
	return parsed.Format(layout)
}

// clock writes a time as Tue 22 Dec, 07:22 in the watch's zone.
func clock(at time.Time) string {
	return at.In(watch.Zone).Format("Mon 2 Jan, 15:04")
}

// ago writes how long ago something was. static/ago.js keeps the same words
// while the page stays open.
func ago(at, now time.Time) string {
	minutes := int(now.Sub(at).Minutes())
	switch {
	case minutes < 1:
		return "just now"
	case minutes < 60:
		return fmt.Sprintf("%d min ago", minutes)
	case minutes < 48*60:
		return fmt.Sprintf("%d h ago", minutes/60)
	default:
		return fmt.Sprintf("%d days ago", minutes/(24*60))
	}
}

func statusWord(s report.Status) string {
	switch s {
	case report.Open:
		return "Open"
	case report.Partial:
		return "Partly open"
	case report.Closed:
		return "Closed"
	default:
		return "Not known"
	}
}

// resortOrNone writes the resort of a pick. A day on which no resort is worth
// it has none.
func resortOrNone(name string) string {
	if name == "" {
		return "No resort"
	}
	return name
}

// resortInText writes the resort of a pick inside a sentence.
func resortInText(name string) string {
	if name == "" {
		return "no resort"
	}
	return name
}

func confidenceWords(c report.Confidence) string {
	switch c {
	case report.High:
		return "Sure"
	case report.Medium:
		return "Fairly sure"
	default:
		return "Not sure yet"
	}
}

func reliabilityWords(r report.Reliability) string {
	switch r {
	case report.Official:
		return "Official"
	case report.Media:
		return "News"
	default:
		return "Not verified"
	}
}

// openOf writes how many are open of all, such as 5 of 8.
func openOf[N int | float64](open, total *N, unit string) string {
	switch {
	case open != nil && total != nil:
		return number(*open) + " of " + number(*total) + unit
	case open != nil:
		return number(*open) + unit
	case total != nil:
		return "Not known, of " + number(*total) + unit
	default:
		return "Not known"
	}
}

func number[N int | float64](n N) string {
	return strconv.FormatFloat(float64(n), 'f', -1, 64)
}

func depth(cm *int) string {
	if cm == nil {
		return "No reading"
	}
	return strconv.Itoa(*cm) + " cm"
}

func snowLine(line [2]int) string {
	if line[0] == line[1] {
		return fmt.Sprintf("Snow above %d m", line[0])
	}
	return fmt.Sprintf("Snow above %d to %d m", line[0], line[1])
}

// resortNames writes the resorts of a forecast. All of the report's resorts
// need no names.
func resortNames(r report.Report, ids []string) string {
	if len(ids) == 0 || len(ids) == len(r.Resorts) {
		return "All resorts"
	}
	names := r.ResortName(ids[0])
	for _, id := range ids[1:] {
		names += ", " + r.ResortName(id)
	}
	return names
}

// statusInText writes a status inside a sentence.
func statusInText(s report.Status) string {
	return strings.ToLower(statusWord(s))
}

// sourcesDisagree says that an item of the resort has a source against it.
func sourcesDisagree(resort report.Resort) bool {
	return slices.ContainsFunc(resort.Items, func(item report.Item) bool {
		return item.ConflictsWith != nil
	})
}
