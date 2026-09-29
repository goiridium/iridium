package gormdriver_test

import (
	"context"
	"testing"

	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/driver/drivertest"
	"github.com/iridiumgo/iridium/core/driver/gormdriver"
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
