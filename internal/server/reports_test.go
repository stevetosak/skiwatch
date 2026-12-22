package server_test

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stevetosak/skiwatch/internal/server"
	"github.com/stevetosak/skiwatch/internal/store"
	"github.com/stevetosak/skiwatch/internal/testdb"
	"github.com/stevetosak/skiwatch/internal/watch"
)

const (
	slug       = "greece-2027"
	token      = "the token of the watch's reporter"
	otherToken = "the token of another watch's reporter"
)

// service is the server over one test's transaction, with a clock that the
// test sets.
type service struct {
	t       *testing.T
	store   store.Store
	now     time.Time
	handler http.Handler
}

// newService has two watches with one reporter each, and no report.
func newService(t *testing.T) *service {
	t.Helper()
	s := &service{t: t, store: store.Store{DB: testdb.Tx(t)}}
	s.addWatch(watch.Watch{Slug: slug, Title: "Greece, New Year 2027", StartsOn: "2027-01-01", EndsOn: "2027-01-03"}, token)
	s.addWatch(watch.Watch{Slug: "other", Title: "Other", StartsOn: "2027-01-01", EndsOn: "2027-01-03"}, otherToken)
	s.handler = server.New(server.Deps{
		Store: s.store,
		Now:   func() time.Time { return s.now },
		Log:   slog.New(slog.DiscardHandler),
	})
	return s
}

func (s *service) addWatch(w watch.Watch, token string) {
	s.t.Helper()
	if err := s.store.AddWatch(s.t.Context(), w); err != nil {
		s.t.Fatal(err)
	}
	stored, err := s.store.Watch(s.t.Context(), w.Slug)
	if err != nil {
		s.t.Fatal(err)
	}
	if err := s.store.AddReporter(s.t.Context(), stored, "claude-task", token); err != nil {
		s.t.Fatal(err)
	}
}

func (s *service) do(request *http.Request) *httptest.ResponseRecorder {
	answer := httptest.NewRecorder()
	s.handler.ServeHTTP(answer, request)
	return answer
}

// post sends a report with a token and wants the given status.
func (s *service) post(authorization, body string, want int) string {
	s.t.Helper()
	request := httptest.NewRequest(http.MethodPost, "/api/watches/"+slug+"/reports", strings.NewReader(body))
	if authorization != "" {
		request.Header.Set("Authorization", authorization)
	}
	answer := s.do(request)
	if answer.Code != want {
		s.t.Fatalf("status %d, want %d: %s", answer.Code, want, answer.Body)
	}
	return answer.Body.String()
}

// stored returns the run ids of the watch's latest reports, the newest first.
func (s *service) stored() []string {
	s.t.Helper()
	w, err := s.store.Watch(s.t.Context(), slug)
	if err != nil {
		s.t.Fatal(err)
	}
	reports, err := s.store.LatestReports(s.t.Context(), w.ID)
	if err != nil {
		s.t.Fatal(err)
	}
	var runs []string
	for _, r := range reports {
		runs = append(runs, r.RunID)
	}
	return runs
}

func sample(t *testing.T, name string) string {
	t.Helper()
	body, err := os.ReadFile("../report/testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}

// The times at which the two samples arrive.
var (
	firstArrives  = time.Date(2026, 12, 21, 18, 21, 0, 0, time.UTC)
	secondArrives = time.Date(2026, 12, 22, 6, 22, 0, 0, time.UTC)
)

func TestPostStoresARunOnce(t *testing.T) {
	s := newService(t)
	s.now = firstArrives
	first := sample(t, "first.json")
	s.post("Bearer "+token, first, http.StatusCreated)
	s.post("Bearer "+token, first, http.StatusOK)
	s.now = secondArrives
	s.post("Bearer "+token, sample(t, "second.json"), http.StatusCreated)
	if got := strings.Join(s.stored(), " "); got != "2026-12-22T07:17+01:00 2026-12-21T19:17+01:00" {
		t.Errorf("stored runs: %s", got)
	}
}

func TestPostRefusesOtherTokens(t *testing.T) {
	s := newService(t)
	s.now = firstArrives
	body := sample(t, "first.json")
	for _, authorization := range []string{"", token, "Bearer ", "Bearer wrong", "Bearer " + otherToken} {
		s.post(authorization, body, http.StatusUnauthorized)
	}
	if runs := s.stored(); len(runs) != 0 {
		t.Errorf("stored runs: %v, want none", runs)
	}
}

func TestPostRefusesARevokedToken(t *testing.T) {
	s := newService(t)
	s.now = firstArrives
	body := sample(t, "first.json")
	s.post("Bearer "+token, body, http.StatusCreated)
	const revoke = `UPDATE reporters SET revoked_at = now() WHERE token_hash = sha256($1::bytea)`
	if _, err := s.store.DB.ExecContext(t.Context(), revoke, []byte(token)); err != nil {
		t.Fatal(err)
	}
	s.post("Bearer "+token, body, http.StatusUnauthorized)
}

func TestPostNamesTheFaultOfAReport(t *testing.T) {
	s := newService(t)
	s.now = firstArrives
	body := strings.Replace(sample(t, "first.json"), `"closed"`, `"shut"`, 1)
	if answer := s.post("Bearer "+token, body, http.StatusUnprocessableEntity); !strings.Contains(answer, "resorts[2].status") {
		t.Errorf("answer: %s", answer)
	}
	s.post("Bearer "+token, `"`+strings.Repeat("x", 1<<20)+`"`, http.StatusRequestEntityTooLarge)
	if runs := s.stored(); len(runs) != 0 {
		t.Errorf("stored runs: %v, want none", runs)
	}
}

func TestPostAfterTheTrip(t *testing.T) {
	s := newService(t)
	s.now = time.Date(2027, 1, 4, 6, 0, 0, 0, time.UTC)
	s.post("Bearer "+token, sample(t, "first.json"), http.StatusConflict)
}
