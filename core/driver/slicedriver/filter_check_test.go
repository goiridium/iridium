package slicedriver

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/goiridium/iridium/core/driver"
)

type checkedRow struct {
	ID        uint
	Status    string
	CreatedAt time.Time
}

// CheckFilter answers, before any query, what applying the filter would.
func TestSliceDriverCheckFilter(t *testing.T) {
	rows := []checkedRow{}
	d := New(&rows, nil)
	if err := d.CheckFilter("Status"); err != nil {
		t.Fatalf("a text field: %v", err)
	}
	for name, want := range map[string]string{"Nope": "names no exported field", "CreatedAt": "time field"} {
		if err := d.CheckFilter(name); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v; want an error mentioning %q", name, err, want)
		}
	}
	d.WithFilter("CreatedAt", func(*checkedRow, driver.Filter) bool { return true })
	if err := d.CheckFilter("CreatedAt"); err != nil {
		t.Fatalf("a time field with its own query: %v", err)
	}
}

// An Exact filter compares the field itself, whatever filter the app registered
// for the table: one that matches part of the text can't tell whether a value
// is taken.
func TestAnExactFilterSkipsTheCustomOne(t *testing.T) {
	rows := []checkedRow{{ID: 1, Status: "active"}, {ID: 2, Status: "inactive"}}
	d := New(&rows, nil).WithFilter("Status", func(row *checkedRow, filter driver.Filter) bool {
		return strings.Contains(row.Status, filter.Get())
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
