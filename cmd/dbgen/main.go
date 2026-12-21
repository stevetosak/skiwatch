// Command dbgen generates the jet query builder and model types from the
// migrated database at DATABASE_URL.
//
//	dbgen -out db/gen
//
// The output holds model/, table/ and enum/ for the public schema; goose's
// own version table is left out.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"

	"github.com/go-jet/jet/v2/generator/metadata"
	"github.com/go-jet/jet/v2/generator/postgres"
	"github.com/go-jet/jet/v2/generator/template"
	jetpostgres "github.com/go-jet/jet/v2/postgres"

	"github.com/stevetosak/skiwatch/db"
)

// gooseTable is goose's version table, which the application never reads.
const gooseTable = "goose_db_version"

func main() {
	out := flag.String("out", "", "directory for the generated code")
	flag.Parse()
	if err := run(context.Background(), *out); err != nil {
		fmt.Fprintln(os.Stderr, "dbgen:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, out string) error {
	if out == "" {
		return errors.New("-out is required")
	}
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		return errors.New("DATABASE_URL is not set")
	}
	database, err := db.Open(ctx, url)
	if err != nil {
		return err
	}
	defer database.Close()
	return postgres.GenerateDB(database.SQL, "public", out, generatorTemplate())
}

// generatorTemplate is jet's default template without the schema folder and
// without goose's version table.
func generatorTemplate() template.Template {
	return template.Default(jetpostgres.Dialect).
		UseSchema(func(schema metadata.Schema) template.Schema {
			return template.DefaultSchema(schema).
				UsePath("").
				UseModel(template.DefaultModel().
					UseTable(func(table metadata.Table) template.TableModel {
						model := template.DefaultTableModel(table)
						model.Skip = table.Name == gooseTable
						return model
					})).
				UseSQLBuilder(template.DefaultSQLBuilder().
					UseTable(func(table metadata.Table) template.TableSQLBuilder {
						builder := template.DefaultTableSQLBuilder(table)
						builder.Skip = table.Name == gooseTable
						return builder
					}))
		})
}
