# Migrations

Each file is one step of the schema, in plain SQL, applied by
[goose](https://pressly.github.io/goose/) in the order of its number:
`00001_<what it adds>.sql`, `00002_…`.

```sql
-- +goose Up
CREATE TABLE …;

-- +goose Down
DROP TABLE …;
```

A migration that has run on the live database is never edited: a later file
changes what it made. After a change, `scripts/db.sh check` applies them all to
an empty database and regenerates the Go code in `db/gen`.
