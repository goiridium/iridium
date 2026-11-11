package slicedriver_test

import (
	"context"
	"testing"

	"github.com/goiridium/iridium/core/driver/slicedriver"
)

type appendedRow struct {
	ID   uint
	Name string
}

func (r appendedRow) GetID() uint { return r.ID }

// The slice driver computed its next ID once, when it was built, so a record
// appended to the slice outside the driver had its ID handed out again by the
// next Create or Upsert. The next ID is recomputed from the store.
func TestTheNextIDSkipsRecordsAppendedOutsideTheDriver(t *testing.T) {
	for name, write := range map[string]func(*slicedriver.SliceDriver[appendedRow], *appendedRow) error{
		"create": func(d *slicedriver.SliceDriver[appendedRow], row *appendedRow) error {
			_, err := d.Create(context.Background(), row)
			return err
		},
		"upsert": func(d *slicedriver.SliceDriver[appendedRow], row *appendedRow) error {
			_, err := d.Upsert(context.Background(), row)
			return err
		},
	} {
		rows := []appendedRow{{ID: 1, Name: "first"}}
		d := slicedriver.NewSliceDriver(&rows, nil)
		rows = append(rows, appendedRow{ID: 2, Name: "appended"})

		created := &appendedRow{Name: "new"}
		if err := write(d, created); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if created.ID != 3 {
			t.Errorf("%s gave the new row ID %d, want 3 (2 is taken)", name, created.ID)
		}
	}
}
