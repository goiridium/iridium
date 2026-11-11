package gormdriver_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/goiridium/iridium/core/driver/drivertest"
	"gorm.io/gorm"
)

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
