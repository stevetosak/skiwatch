package db_test

import (
	"database/sql"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/stevetosak/skiwatch/internal/testdb"
)

// The SQLSTATE codes of the faults that the schema's rules raise.
const (
	uniqueViolation     = "23505"
	foreignKeyViolation = "23503"
	checkViolation      = "23514"
)

// Two watches with one reporter each, and one report of the first.
const sample = `
WITH w AS (
    INSERT INTO watches (slug, title, starts_on, ends_on) VALUES
        ('test-one', 'One', '2027-01-01', '2027-01-03'),
        ('test-two', 'Two', '2027-02-01', '2027-02-01')
    RETURNING id, slug
), r AS (
    INSERT INTO reporters (watch_id, name, token_hash)
    SELECT id, slug, sha256(slug::bytea) FROM w
    RETURNING id, watch_id, name
)
INSERT INTO reports (watch_id, reporter_id, run_id, generated_at, body)
SELECT watch_id, id, 'run-1', now(), '{}' FROM r WHERE name = 'test-one'`

// addReport inserts a report of the reporter named $2 for the watch $1.
const addReport = `
INSERT INTO reports (watch_id, reporter_id, run_id, generated_at, body)
SELECT w.id, r.id, $3, now(), $4::jsonb
FROM watches w, reporters r WHERE w.slug = $1 AND r.name = $2`

func TestSchemaRules(t *testing.T) {
	const addWatch = `INSERT INTO watches (slug, title, starts_on, ends_on) VALUES ($1, $2, $3, $4)`
	const addReporter = `
		INSERT INTO reporters (watch_id, name, token_hash)
		SELECT id, 'new', $1::bytea FROM watches WHERE slug = 'test-one'`
	for _, tc := range []struct {
		name  string
		query string
		args  []any
		want  string // the SQLSTATE, or "" when the row is accepted
	}{
		{"a watch", addWatch, []any{"three-2027", "Three", "2027-01-01", "2027-01-01"}, ""},
		{"a slug that is taken", addWatch, []any{"test-one", "Three", "2027-01-01", "2027-01-03"}, uniqueViolation},
		{"a slug that no address holds", addWatch, []any{"Test One", "Three", "2027-01-01", "2027-01-03"}, checkViolation},
		{"a trip that ends before it starts", addWatch, []any{"three", "Three", "2027-01-03", "2027-01-01"}, checkViolation},
		{"a token hash that is no SHA-256", addReporter, []any{[]byte("short")}, checkViolation},
		{"a report", addReport, []any{"test-one", "test-one", "run-2", `{}`}, ""},
		{"the same run again", addReport, []any{"test-one", "test-one", "run-1", `{}`}, uniqueViolation},
		{"the same run id of another watch", addReport, []any{"test-two", "test-two", "run-1", `{}`}, ""},
		{"a report by the other watch's reporter", addReport, []any{"test-one", "test-two", "run-2", `{}`}, foreignKeyViolation},
		{"a report that is no object", addReport, []any{"test-one", "test-one", "run-2", `[]`}, checkViolation},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tx := testdb.Tx(t)
			if _, err := tx.ExecContext(t.Context(), sample); err != nil {
				t.Fatalf("load the sample: %v", err)
			}
			result, err := tx.ExecContext(t.Context(), tc.query, tc.args...)
			if got := sqlState(err); got != tc.want {
				t.Fatalf("SQLSTATE %q (%v), want %q", got, err, tc.want)
			}
			if tc.want == "" {
				requireOneRow(t, result)
			}
		})
	}
}

func sqlState(err error) string {
	if err == nil {
		return ""
	}
	if fault, ok := errors.AsType[*pgconn.PgError](err); ok {
		return fault.Code
	}
	return err.Error()
}

func requireOneRow(t *testing.T, result sql.Result) {
	t.Helper()
	if rows, err := result.RowsAffected(); err != nil || rows != 1 {
		t.Fatalf("%d rows inserted (%v), want 1", rows, err)
	}
}
