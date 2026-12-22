package gormdriver_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"gorm.io/gorm"
)

type checkedOrder struct {
	ID        uint
	Status    string
	CreatedAt time.Time
}

// CheckFilter answers, before any query, what applying the filter would.
func TestGormDriver_CheckFilter(t *testing.T) {
	db := newSQLiteDB(t, &checkedOrder{})
	d := gormdriver.New[checkedOrder](db)
	// A name that is no field of the model may still be a column of the table.
	for _, name := range []string{"Status", "status_code"} {
		if err := d.CheckFilter(name); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
	}
	for name, want := range map[string]string{"CreatedAt": "time field", "bad name;": "unsafe"} {
		if err := d.CheckFilter(name); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v; want an error mentioning %q", name, err, want)
		}
	}
	d.WithFilter("CreatedAt", func(query *gorm.DB, _ driver.Filter) *gorm.DB { return query })
	if err := d.CheckFilter("CreatedAt"); err != nil {
		t.Fatalf("a time field with its own query: %v", err)
	}
}

// An Exact filter compares the column itself, whatever filter the app
// registered for the table: one that matches part of the text can't tell whether
// a value is taken.
func TestAnExactFilterSkipsTheCustomOne(t *testing.T) {
	db := newSQLiteDB(t, &checkedOrder{})
	if err := db.Create([]checkedOrder{{Status: "active"}, {Status: "inactive"}}).Error; err != nil {
		t.Fatal(err)
	}
	d := gormdriver.New[checkedOrder](db).WithFilter("Status", func(query *gorm.DB, filter driver.Filter) *gorm.DB {
		return query.Where("status LIKE ?", "%"+filter.Get()+"%")
	})
	for exact, want := range map[bool]int64{false: 2, true: 1} {
		page, err := d.Query(context.Background(), driver.Query{Limit: 10, Filters: []driver.Filter{{Name: "Status", Values: []string{"active"}, Exact: exact}}})
		if err != nil {
			t.Fatal(err)
		}
		if page.Total != want {
			t.Errorf("Exact %v: %d rows, want %d", exact, page.Total, want)
		}
	}
}

// CheckColumn tells a field the table stores from one it doesn't.
func TestGormDriver_CheckColumn(t *testing.T) {
	type customer struct {
		ID   uint
		Name string
	}
	type invoice struct {
		ID         uint
		Number     string `gorm:"column:invoice_no"`
		Confirmed  bool   `gorm:"-"`
		CustomerID uint
		Customer   customer
	}
	d := gormdriver.New[invoice](newSQLiteDB(t, &customer{}, &invoice{}))
	for name, stored := range map[string]bool{"Number": true, "CustomerID": true, "Confirmed": false, "Customer": false, "Total": false} {
		if err := d.CheckColumn(name); (err == nil) != stored {
			t.Errorf("%s: %v, want stored %v", name, err, stored)
		}
	}
}
