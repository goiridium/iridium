package gormdriver_test

import (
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
	d := gormdriver.NewGormDriver[checkedOrder](db)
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
