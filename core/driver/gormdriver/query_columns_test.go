package gormdriver_test

import (
	"context"
	"strings"
	"testing"

	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/drivertest"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	pgdriver "gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// postgresDryRun opens a Postgres dialect in dry-run mode (it never connects)
// and returns the SQL of every query statement built through it.
func postgresDryRun(t *testing.T) (*gorm.DB, *[]string) {
	t.Helper()
	db, err := gorm.Open(pgdriver.New(pgdriver.Config{DSN: "host=127.0.0.1 port=1 user=none dbname=none sslmode=disable"}), &gorm.Config{
		DryRun:               true,
		DisableAutomaticPing: true,
		Logger:               logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("open Postgres dialect: %v", err)
	}
	statements := &[]string{}
	if err := db.Callback().Query().After("gorm:query").Register("test:capture", func(tx *gorm.DB) {
		*statements = append(*statements, tx.Dialector.Explain(tx.Statement.SQL.String(), tx.Statement.Vars...))
	}); err != nil {
		t.Fatal(err)
	}
	return db, statements
}

// Postgres folds unquoted names to lower case but not quoted ones, so a
// default filter written as "Status" names no column there (the column is
// status), and a multi-word field (CountryCode, column country_code) matches
// nothing on any database. Default filters, searches and sorts use the
// model's column, qualified with its table.
func TestDefaultQueriesUseTheModelColumnOnPostgres(t *testing.T) {
	db, statements := postgresDryRun(t)
	d := gormdriver.New[drivertest.TestModel](db)
	_, err := d.Query(context.Background(), driver.Query{
		Filters: []driver.Filter{
			{Name: "Status", Values: []string{"open"}},
			{Name: "CountryCode", Values: []string{"FR"}},
		},
		Search: driver.Search{Value: "par", Fields: []string{"Name", "CountryCode"}},
		Sorts:  []driver.Sort{{Field: "CountryCode", Direction: driver.Descending}},
		Limit:  10,
	})
	if err != nil {
		t.Fatalf("Query: %v", err)
	}
	if len(*statements) == 0 {
		t.Fatal("no statement was built")
	}
	sql := (*statements)[0]
	for _, want := range []string{
		`"test_models"."status" = 'open'`,
		`"test_models"."country_code" = 'FR'`,
		`"test_models"."name")` + " LIKE ",
		`"test_models"."country_code")` + " LIKE ",
	} {
		if !strings.Contains(sql, want) {
			t.Errorf("statement lacks %s:\n%s", want, sql)
		}
	}
	for _, unwanted := range []string{`"Status"`, `"CountryCode"`, "Name LIKE", "CountryCode LIKE"} {
		if strings.Contains(sql, unwanted) {
			t.Errorf("statement uses the Go field name %s:\n%s", unwanted, sql)
		}
	}
}

// A field through a relation is only preloaded, never joined, so a default
// filter, search or sort on it can't work; the error says what to register
// instead of the database's "no such column".
func TestDefaultQueriesRefuseRelationFieldsWithAClearError(t *testing.T) {
	db := newSQLiteDB(t, &drivertest.TestUser{}, &drivertest.TestModelWithUser{})
	d := gormdriver.New[drivertest.TestModelWithUser](db)
	for name, query := range map[string]driver.Query{
		"filter": {Filters: []driver.Filter{{Name: "User.Name", Values: []string{"Ann"}}}, Limit: 10},
		"search": {Search: driver.Search{Value: "Ann", Fields: []string{"User.Name"}}, Limit: 10},
		"sort":   {Sorts: []driver.Sort{{Field: "User.Name", Direction: driver.Ascending}}, Limit: 10},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := d.Query(context.Background(), query)
			if err == nil || !strings.Contains(err.Error(), "relation") || !strings.Contains(err.Error(), "With") {
				t.Fatalf("Query error = %v, want one naming the relation and the custom %s to register", err, name)
			}
		})
	}
}

// The default search reads the typed text literally and ignores case on
// every database: Postgres LIKE is case-sensitive, % and _ are wildcards to
// LIKE, and Postgres has no LIKE (or LOWER) for a number column.
func TestDefaultSearchOnPostgresIgnoresCaseAndWildcards(t *testing.T) {
	db, statements := postgresDryRun(t)
	d := gormdriver.New[drivertest.TestModel](db)
	_, err := d.Query(context.Background(), driver.Query{
		Search: driver.Search{Value: "Par%_!", Fields: []string{"Name", "Score"}},
		Limit:  10,
	})
	if err != nil {
		t.Fatalf("Query: %v", err)
	}
	if len(*statements) == 0 {
		t.Fatal("no statement was built")
	}
	sql := (*statements)[0]
	for _, want := range []string{
		`LOWER("test_models"."name") LIKE LOWER('%Par!%!_!!%') ESCAPE '!'`,
		`LOWER(CAST("test_models"."score" AS TEXT)) LIKE LOWER('%Par!%!_!!%') ESCAPE '!'`,
	} {
		if !strings.Contains(sql, want) {
			t.Errorf("statement lacks %s:\n%s", want, sql)
		}
	}
}

// uuidKeyed is keyed by a uuid held in a Go string, as Postgres apps often key
// their records.
type uuidKeyed struct {
	ID   string `gorm:"type:uuid;primaryKey"`
	Name string
}

// A string whose column a type tag makes a uuid isn't text to Postgres, which
// has no LOWER for a uuid: a search of a table with such a column searchable
// failed whatever was typed, and the table didn't load.
func TestDefaultSearchOnPostgresCastsTextOfAnotherColumnType(t *testing.T) {
	db, statements := postgresDryRun(t)
	d := gormdriver.New[uuidKeyed](db)
	_, err := d.Query(context.Background(), driver.Query{
		Search: driver.Search{Value: "ada", Fields: []string{"ID", "Name"}},
		Limit:  10,
	})
	if err != nil {
		t.Fatalf("Query: %v", err)
	}
	if len(*statements) == 0 {
		t.Fatal("no statement was built")
	}
	sql := (*statements)[0]
	for _, want := range []string{
		`LOWER(CAST("uuid_keyeds"."id" AS TEXT)) LIKE`,
		`LOWER("uuid_keyeds"."name") LIKE`,
	} {
		if !strings.Contains(sql, want) {
			t.Errorf("statement lacks %s:\n%s", want, sql)
		}
	}
}
