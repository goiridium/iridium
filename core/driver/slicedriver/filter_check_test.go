package slicedriver

import (
	"strings"
	"testing"
	"time"

	"github.com/iridiumgo/iridium/core/driver"
)

type checkedRow struct {
	ID        uint
	Status    string
	CreatedAt time.Time
}

// CheckFilter answers, before any query, what applying the filter would.
func TestSliceDriverCheckFilter(t *testing.T) {
	rows := []checkedRow{}
	d := NewSliceDriver(&rows, nil)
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
