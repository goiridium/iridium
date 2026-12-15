package gormdriver_test

import (
	"context"
	"testing"

	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/drivertest"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"gorm.io/gorm"
)

// New built its drivers on the one database SetGlobalDB was given, so two
// apps in one process (or two tests) read and wrote whichever database was
// set last. Each driver is built on the database it is given.
func TestEachDriverUsesItsOwnDatabase(t *testing.T) {
	drivers := map[string]*gormdriver.GormDriver[drivertest.TestModel]{}
	for _, name := range []string{"first", "second"} {
		db := newSQLiteDB(t, &drivertest.TestModel{})
		if err := db.Create(&drivertest.TestModel{Name: name}).Error; err != nil {
			t.Fatal(err)
		}
		drivers[name] = gormdriver.New[drivertest.TestModel](db)
	}

	for name, d := range drivers {
		page, err := d.Query(context.Background(), driver.Query{Limit: 10})
		if err != nil {
			t.Fatalf("Query: %v", err)
		}
		if len(page.Models) != 1 || page.Models[0].Name != name {
			t.Fatalf("the driver on the %s database read %+v", name, page.Models)
		}
	}
}

// A driver built without a database failed on its first query, far from
// the mistake.
func TestNewRefusesANilDatabase(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("New accepted a nil database")
		}
	}()
	gormdriver.New[drivertest.TestModel](nil)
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

	scoped := gormdriver.New[drivertest.TestModel](db).WithGlobalQuery(func(q *gorm.DB) *gorm.DB {
		return q.Where("status = ?", "open")
	})
	all := gormdriver.New[drivertest.TestModel](db)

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
