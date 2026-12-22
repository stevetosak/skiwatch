// Package testdb gives a test the migrated database at DATABASE_URL. Each test
// works in its own transaction, which is rolled back when the test ends.
package testdb

import (
	"database/sql"
	"os"
	"testing"

	"github.com/stevetosak/skiwatch/db"
)

// emptyTables removes what a local run left, inside the test's transaction
// only.
const emptyTables = `DELETE FROM reports; DELETE FROM reporters; DELETE FROM watches`

// Tx returns a transaction over empty tables for one test. Without DATABASE_URL the test is
// skipped; scripts/db.sh check always sets it.
func Tx(t *testing.T) *sql.Tx {
	t.Helper()
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		t.Skip("DATABASE_URL is not set; run scripts/db.sh check")
	}
	database, err := db.Open(t.Context(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(database.Close)
	tx, err := database.SQL.Begin()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tx.Rollback() })
	if _, err := tx.ExecContext(t.Context(), emptyTables); err != nil {
		t.Fatalf("empty the tables: %v", err)
	}
	return tx
}
