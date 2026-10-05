package gormdriver_test

import (
	"context"
	"testing"

	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/driver/drivertest"
	"github.com/iridiumgo/iridium/core/driver/gormdriver"
	"gorm.io/gorm"
)

// NewGormDriver used to set the registry's database behind a sync.Once, so
// the first driver ever built (an audit log's own database, another test's)
// fixed the database of every Get, and SetGlobalDB was then ignored: Get read
// and wrote the wrong database without an error.
func TestGetUsesTheDatabaseSetGlobalDBWasGiven(t *testing.T) {
	other := newSQLiteDB(t, &drivertest.TestModel{})
	gormdriver.NewGormDriver[drivertest.TestModel](other)

	for _, name := range []string{"first", "second"} {
		db := newSQLiteDB(t, &drivertest.TestModel{})
		if err := db.Create(&drivertest.TestModel{Name: name}).Error; err != nil {
			t.Fatal(err)
		}
		gormdriver.SetGlobalDB(db)

		page, err := gormdriver.Get[drivertest.TestModel]().Query(context.Background(), driver.Query{Limit: 10})
		if err != nil {
			t.Fatalf("Query: %v", err)
		}
		if len(page.Models) != 1 || page.Models[0].Name != name {
			t.Fatalf("after SetGlobalDB with the %s database, Get read %+v", name, page.Models)
		}
	}
}

// Two resources on the same model each took Get[T]() and configured it. Get
// used to hand both the same driver, so the scope one resource set with
// WithGlobalQuery also narrowed the other resource's table (and a second
// WithGlobalQuery replaced the first).
func TestGetGivesEachCallerItsOwnDriver(t *testing.T) {
	db := newSQLiteDB(t, &drivertest.TestModel{})
	for _, m := range []drivertest.TestModel{{Name: "a", Status: "open"}, {Name: "b", Status: "closed"}} {
		if err := db.Create(&m).Error; err != nil {
			t.Fatal(err)
		}
	}
	gormdriver.SetGlobalDB(db)

	scoped := gormdriver.Get[drivertest.TestModel]().WithGlobalQuery(func(q *gorm.DB) *gorm.DB {
		return q.Where("status = ?", "open")
	})
	all := gormdriver.Get[drivertest.TestModel]()

	page, err := all.Query(context.Background(), driver.Query{Limit: 10})
	if err != nil {
		t.Fatalf("Query: %v", err)
	}
	if len(page.Models) != 2 {
		t.Fatalf("the unscoped resource saw %d rows, want 2 (the other resource's scope leaked into it)", len(page.Models))
	}
	page, err = scoped.Query(context.Background(), driver.Query{Limit: 10})
	if err != nil {
		t.Fatalf("Query: %v", err)
	}
	if len(page.Models) != 1 || page.Models[0].Name != "a" {
		t.Fatalf("the scoped resource saw %+v, want only a", page.Models)
	}
}
