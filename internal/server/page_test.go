package server_test

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stevetosak/skiwatch/internal/server"
)

// get opens a page and returns its HTML.
func (s *service) get(path string, want int) string {
	s.t.Helper()
	answer := s.do(httptest.NewRequest(http.MethodGet, path, nil))
	if answer.Code != want {
		s.t.Fatalf("GET %s: %d, want %d", path, answer.Code, want)
	}
	if answer.Header().Get("X-Robots-Tag") != "noindex" {
		s.t.Errorf("GET %s can be listed by a search engine", path)
	}
	return answer.Body.String()
}

// wantText checks what a page says, without its tags.
func wantText(t *testing.T, page string, texts ...string) {
	t.Helper()
	for _, text := range texts {
		if !strings.Contains(plain(page), text) {
			t.Errorf("the page does not say %q:\n%s", text, plain(page))
		}
	}
}

func wantNoText(t *testing.T, page string, texts ...string) {
	t.Helper()
	for _, text := range texts {
		if strings.Contains(plain(page), text) {
			t.Errorf("the page says %q", text)
		}
	}
}

// plain takes the tags out of a page and leaves one space between words.
func plain(page string) string {
	var text strings.Builder
	inTag := false
	for _, r := range page {
		switch {
		case r == '<':
			inTag = true
		case r == '>':
			inTag = false
		case !inTag:
			text.WriteRune(r)
		}
	}
	return strings.Join(strings.Fields(text.String()), " ")
}

const (
	oldNote  = "This report is old."
	overNote = "The trip is over."
)

func TestPageShowsTheLatestReportAndItsChanges(t *testing.T) {
	s := newService(t)
	s.now = firstArrives
	wantText(t, s.get("/w/"+slug, http.StatusOK), "There is no report yet.")

	s.post("Bearer "+token, sample(t, "first.json"), http.StatusCreated)
	page := s.get("/w/"+slug, http.StatusOK)
	wantText(t, page, "3-5 Pigadia is the only resort with real skiing", "They disagree")
	wantNoText(t, page, "Changed since", oldNote, overNote)

	s.now = secondArrives
	s.post("Bearer "+token, sample(t, "second.json"), http.StatusCreated)
	s.now = secondArrives.Add(3 * time.Hour)
	page = s.get("/w/"+slug, http.StatusOK)
	wantText(t, page,
		"Updated 3 h ago",
		"Seli opened its first lifts",
		"Changed since Mon 21 Dec, 19:21",
		"was closed, now Partly open",
		"was 3-5 Pigadia, now Seli",
		"was no resort, now Voras–Kaimaktsalan",
		"No reading",
		"Not verified")
	wantNoText(t, page, "3-5 Pigadia is the only resort with real skiing", oldNote, overNote)
}

func TestPageSaysThatNothingChanged(t *testing.T) {
	s := newService(t)
	s.now = firstArrives
	first := sample(t, "first.json")
	s.post("Bearer "+token, first, http.StatusCreated)
	s.now = firstArrives.Add(time.Hour)
	s.post("Bearer "+token, strings.Replace(first, "2026-12-21T19:17+01:00", "run again by hand", 1), http.StatusCreated)
	wantText(t, s.get("/w/"+slug, http.StatusOK), "No resort opened or closed, and the picks are the same.")
}

func TestPageSaysThatTheReportIsOld(t *testing.T) {
	s := newService(t)
	s.now = firstArrives
	s.post("Bearer "+token, sample(t, "first.json"), http.StatusCreated)
	s.now = firstArrives.Add(14*time.Hour - time.Second)
	wantNoText(t, s.get("/w/"+slug, http.StatusOK), oldNote)
	s.now = firstArrives.Add(14 * time.Hour)
	wantText(t, s.get("/w/"+slug, http.StatusOK), oldNote)
}

func TestPageAfterTheTrip(t *testing.T) {
	s := newService(t)
	s.now = firstArrives
	s.post("Bearer "+token, sample(t, "first.json"), http.StatusCreated)
	s.now = time.Date(2027, 1, 3, 23, 0, 0, 0, time.UTC) // midnight in Skopje
	page := s.get("/w/"+slug, http.StatusOK)
	wantText(t, page, overNote, "3-5 Pigadia is the only resort with real skiing")
	wantNoText(t, page, oldNote)
}

// A report is text from the web, so its markup has to stay text.
func TestPageEscapesAReport(t *testing.T) {
	s := newService(t)
	s.now = firstArrives
	body := strings.Replace(sample(t, "first.json"), "Baby lifts only", "<script>alert(1)</script>", 1)
	s.post("Bearer "+token, body, http.StatusCreated)
	if page := s.get("/w/"+slug, http.StatusOK); strings.Contains(page, "<script>alert") {
		t.Error("the page runs a script from a report")
	}
}

func TestUnknownAddresses(t *testing.T) {
	s := newService(t)
	for _, path := range []string{"/", "/w/none", "/metrics"} {
		wantText(t, s.get(path, http.StatusNotFound), "No page here")
	}
}

func TestMetricOfTheLastReport(t *testing.T) {
	s := newService(t)
	s.now = firstArrives
	s.post("Bearer "+token, sample(t, "first.json"), http.StatusCreated)
	metrics := server.NewMetrics(server.Deps{
		Store: s.store,
		Now:   func() time.Time { return s.now },
		Log:   slog.New(slog.DiscardHandler),
	})
	read := func() string {
		answer := httptest.NewRecorder()
		metrics.ServeHTTP(answer, httptest.NewRequest(http.MethodGet, "/metrics", nil))
		return answer.Body.String()
	}
	const line = `skiwatch_last_report_timestamp_seconds{watch="greece-2027"} 1797877260`
	if got := read(); !strings.Contains(got, line+"\n") || !strings.Contains(got, `{watch="other"} `) {
		t.Errorf("metrics:\n%s\nwant the line %s, and one for the watch without a report", got, line)
	}
	s.now = time.Date(2027, 1, 4, 0, 0, 0, 0, time.UTC)
	if got := read(); strings.Contains(got, "{watch=") {
		t.Errorf("a trip that is over still has a metric:\n%s", got)
	}
}
