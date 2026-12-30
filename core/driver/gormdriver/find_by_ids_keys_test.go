package gormdriver_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/drivertest"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"gorm.io/gorm"
)

type bigintKeyed struct {
	ID int64 `gorm:"type:bigint;primaryKey"`
}

type textKeyed struct {
	ID string `gorm:"primaryKey"`
}

// FindByID asked the database for a key the column can't hold, and Postgres
// refused the query ("invalid input syntax for type uuid"): the lookup failed,
// and the log said so, though the answer is only that no record has that key.
func TestFindByIDDoesNotAskForAKeyTheColumnCannotHold(t *testing.T) {
	db, statements := postgresDryRun(t)
	const id = "0b2c7a52-6f0e-4c1c-9d6b-3f1f8f0a7c11"
	for name, c := range map[string]struct {
		find  func(ctx context.Context, id string) error
		held  []string
		never []string
	}{
		"an integer":            {findIn[drivertest.TestModel](db), []string{"7"}, []string{"abc", "1.5", "-1", "", "99999999999999999999"}},
		"an integer set by tag": {findIn[bigintKeyed](db), []string{"7", "-7"}, []string{"abc", "7a"}},
		"a uuid":                {findIn[uuidKeyed](db), []string{id}, []string{"not-a-uuid", "7", ""}},
		"text":                  {findIn[textKeyed](db), []string{"abc", id}, []string{"a\x00b", "\xff"}},
	} {
		t.Run(name, func(t *testing.T) {
			for _, key := range c.held {
				*statements = nil
				if _ = c.find(context.Background(), key); len(*statements) != 1 {
					t.Errorf("FindByID(%q) sent %d queries, want one", key, len(*statements))
				}
			}
			for _, key := range c.never {
				*statements = nil
				if err := c.find(context.Background(), key); !errors.Is(err, driver.ErrNotFound) {
					t.Errorf("FindByID(%q) = %v, want driver.ErrNotFound", key, err)
				}
				if len(*statements) != 0 {
					t.Errorf("FindByID(%q) asked the database: %s", key, (*statements)[0])
				}
			}
		})
	}
}

func findIn[T any](db *gorm.DB) func(context.Context, string) error {
	d := gormdriver.New[T](db)
	return func(ctx context.Context, id string) error {
		_, err := d.FindByID(ctx, id)
		return err
	}
}

// SQLite keeps any text in a column of any type, so a uuid column there can
// hold a key that isn't one.
func TestFindByIDTakesAnyTextForAUUIDColumnOnSQLite(t *testing.T) {
	db := newSQLiteDB(t, &uuidKeyed{})
	if err := db.Create(&uuidKeyed{ID: "order-7"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := findIn[uuidKeyed](db)(context.Background(), "order-7"); err != nil {
		t.Errorf("FindByID of a record that is there: %v", err)
	}
}

// FindByIDs sent every id to the database, so an id the key column can't
// hold ("not-an-id" for an integer key) failed the whole query on a database
// that checks the cast, as Postgres does. Such ids are left out before the
// query now, and the records of the others come back as before.
func TestFindByIDsLeavesOutKeysTheColumnCannotHold(t *testing.T) {
	d, db := newTestDriverRaw(t)
	for _, name := range []string{"first", "second", "third"} {
		if err := db.Create(&drivertest.TestModel{Name: name}).Error; err != nil {
			t.Fatal(err)
		}
	}
	var sent []any
	if err := db.Callback().Query().After("gorm:query").Register("capture_vars", func(tx *gorm.DB) {
		sent = append(sent, tx.Statement.Vars...)
	}); err != nil {
		t.Fatal(err)
	}

	found, err := d.FindByIDs(context.Background(), []string{"not-an-id", "3", "1.5", "-1", "", "1"})
	if err != nil {
		t.Fatalf("FindByIDs: %v", err)
	}
	got := make([]uint, len(found))
	for i, record := range found {
		got[i] = record.ID
	}
	if fmt.Sprint(got) != "[3 1]" {
		t.Errorf("found %v, want [3 1]", got)
	}
	for _, value := range sent {
		switch value {
		case "not-an-id", "1.5", "-1", "":
			t.Errorf("the query was sent %q, which the key column cannot hold", value)
		}
	}
}
