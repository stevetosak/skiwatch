// Package store reads and writes skiwatch's tables. The rules that hold for
// every row are in db/migrations.
package store

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	. "github.com/go-jet/jet/v2/postgres" //nolint:revive // jet's queries read as SQL this way
	"github.com/go-jet/jet/v2/qrm"

	"github.com/stevetosak/skiwatch/db/gen/model"
	"github.com/stevetosak/skiwatch/db/gen/table"
	"github.com/stevetosak/skiwatch/internal/report"
	"github.com/stevetosak/skiwatch/internal/watch"
)

// ErrNotFound says that no row matches.
var ErrNotFound = errors.New("not found")

// Store runs its queries on DB, which is a *sql.DB or a *sql.Tx.
type Store struct {
	DB qrm.DB
}

// Reporter is a sender of reports and the one watch it reports for.
type Reporter struct {
	ID    int64
	Watch watch.Watch
}

// StoredReport is a report and the time at which it arrived, by our clock.
type StoredReport struct {
	report.Report
	ReceivedAt time.Time
}

// LastReport says when the newest report of a watch arrived. A watch without
// one has the time at which the watch was made.
type LastReport struct {
	Watch watch.Watch
	At    time.Time
}

// Watch returns the watch at /w/<slug>.
func (s Store) Watch(ctx context.Context, slug string) (watch.Watch, error) {
	var row model.Watches
	err := SELECT(table.Watches.AllColumns).
		FROM(table.Watches).
		WHERE(table.Watches.Slug.EQ(String(slug))).
		QueryContext(ctx, s.DB, &row)
	if err != nil {
		return watch.Watch{}, readFault("read watch", err)
	}
	return toWatch(row), nil
}

// Reporter returns the reporter of a watch that has this token. A revoked
// token, an unknown one and one of another watch are all ErrNotFound.
func (s Store) Reporter(ctx context.Context, slug, token string) (Reporter, error) {
	var row struct {
		model.Reporters
		model.Watches
	}
	err := SELECT(table.Reporters.AllColumns, table.Watches.AllColumns).
		FROM(table.Reporters.
			INNER_JOIN(table.Watches, table.Watches.ID.EQ(table.Reporters.WatchID))).
		WHERE(AND(
			table.Watches.Slug.EQ(String(slug)),
			table.Reporters.TokenHash.EQ(Bytea(hash(token))),
			table.Reporters.RevokedAt.IS_NULL(),
		)).
		QueryContext(ctx, s.DB, &row)
	if err != nil {
		return Reporter{}, readFault("read reporter", err)
	}
	return Reporter{ID: row.Reporters.ID, Watch: toWatch(row.Watches)}, nil
}

// AddReport stores a report that arrived at the given time. It returns false,
// and changes nothing, when the watch has a report of the same run.
func (s Store) AddReport(ctx context.Context, from Reporter, r report.Report, at time.Time) (bool, error) {
	body, err := json.Marshal(r)
	if err != nil {
		return false, fmt.Errorf("encode report: %w", err)
	}
	result, err := table.Reports.
		INSERT(table.Reports.WatchID, table.Reports.ReporterID, table.Reports.RunID,
			table.Reports.GeneratedAt, table.Reports.ReceivedAt, table.Reports.Body).
		VALUES(from.Watch.ID, from.ID, r.RunID, r.GeneratedAt, at, string(body)).
		ON_CONFLICT(table.Reports.WatchID, table.Reports.RunID).DO_NOTHING().
		ExecContext(ctx, s.DB)
	if err != nil {
		return false, fmt.Errorf("store report: %w", err)
	}
	rows, err := result.RowsAffected()
	return rows == 1, err
}

// LatestReports returns the newest report of a watch and the one before it, the
// newest first. There are fewer while the watch is new.
func (s Store) LatestReports(ctx context.Context, watchID int64) ([]StoredReport, error) {
	var rows []model.Reports
	err := SELECT(table.Reports.AllColumns).
		FROM(table.Reports).
		WHERE(table.Reports.WatchID.EQ(Int64(watchID))).
		ORDER_BY(table.Reports.ReceivedAt.DESC(), table.Reports.ID.DESC()).
		LIMIT(2).
		QueryContext(ctx, s.DB, &rows)
	if err != nil {
		return nil, fmt.Errorf("read reports: %w", err)
	}
	reports := make([]StoredReport, len(rows))
	for i, row := range rows {
		reports[i].ReceivedAt = row.ReceivedAt
		if err := json.Unmarshal([]byte(row.Body), &reports[i].Report); err != nil {
			return nil, fmt.Errorf("decode report %d: %w", row.ID, err)
		}
	}
	return reports, nil
}

// LastReports returns the time of the newest report of every watch.
func (s Store) LastReports(ctx context.Context) ([]LastReport, error) {
	var rows []struct {
		model.Watches
		LastAt time.Time
	}
	err := SELECT(
		table.Watches.AllColumns,
		COALESCE(MAX(table.Reports.ReceivedAt), table.Watches.CreatedAt).AS("last_at"),
	).
		FROM(table.Watches.
			LEFT_JOIN(table.Reports, table.Reports.WatchID.EQ(table.Watches.ID))).
		GROUP_BY(table.Watches.ID).
		ORDER_BY(table.Watches.Slug).
		QueryContext(ctx, s.DB, &rows)
	if err != nil {
		return nil, fmt.Errorf("read the last reports: %w", err)
	}
	last := make([]LastReport, len(rows))
	for i, row := range rows {
		last[i] = LastReport{Watch: toWatch(row.Watches), At: row.LastAt}
	}
	return last, nil
}

// AddWatch makes a watch.
func (s Store) AddWatch(ctx context.Context, w watch.Watch) error {
	startsOn, err := time.Parse(time.DateOnly, w.StartsOn)
	if err != nil {
		return fmt.Errorf("first day: %w", err)
	}
	endsOn, err := time.Parse(time.DateOnly, w.EndsOn)
	if err != nil {
		return fmt.Errorf("last day: %w", err)
	}
	_, err = table.Watches.
		INSERT(table.Watches.Slug, table.Watches.Title, table.Watches.StartsOn, table.Watches.EndsOn).
		VALUES(w.Slug, w.Title, DateT(startsOn), DateT(endsOn)).
		ExecContext(ctx, s.DB)
	if err != nil {
		return fmt.Errorf("add watch: %w", err)
	}
	return nil
}

// AddReporter makes a reporter for a watch. Only the hash of its token is
// stored.
func (s Store) AddReporter(ctx context.Context, w watch.Watch, name, token string) error {
	_, err := table.Reporters.
		INSERT(table.Reporters.WatchID, table.Reporters.Name, table.Reporters.TokenHash).
		VALUES(w.ID, name, hash(token)).
		ExecContext(ctx, s.DB)
	if err != nil {
		return fmt.Errorf("add reporter: %w", err)
	}
	return nil
}

func hash(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

func toWatch(row model.Watches) watch.Watch {
	return watch.Watch{
		ID:       row.ID,
		Slug:     row.Slug,
		Title:    row.Title,
		StartsOn: row.StartsOn.Format(time.DateOnly),
		EndsOn:   row.EndsOn.Format(time.DateOnly),
	}
}

func readFault(what string, err error) error {
	if errors.Is(err, qrm.ErrNoRows) {
		return ErrNotFound
	}
	return fmt.Errorf("%s: %w", what, err)
}
