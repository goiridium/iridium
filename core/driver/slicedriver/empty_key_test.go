package slicedriver_test

import (
	"context"
	"strings"
	"testing"
	"uuid"

	"github.com/goiridium/iridium/core/driver/slicedriver"
)

type uuidRow struct {
	ID   uuid.UUID
	Name string
}

// textUUIDRow gives its key as text itself.
type textUUIDRow struct {
	ID   uuid.UUID
	Name string
}

func (r textUUIDRow) GetID() string { return r.ID.String() }

// A new record whose uuid.UUID key was left empty was saved under the uuid of
// zeros, and the next one refused, because "00000000-0000-..." already
// existed. The driver numbers a record that has no key, and a uuid isn't a
// number, so it says that the key needs filling in, and stores nothing.
func TestAnEmptyKeyThatIsNoNumberIsRefused(t *testing.T) {
	refused := func(name string, err error, stored int) {
		t.Helper()
		if err == nil || !strings.Contains(err.Error(), "uuid.UUID") || !strings.Contains(err.Error(), "fill it in") {
			t.Errorf("%s: %v, want an error that names uuid.UUID and says to fill it in", name, err)
		}
		if stored != 1 {
			t.Errorf("%s: the slice holds %d records, want the 1 it had", name, stored)
		}
	}
	ctx := context.Background()

	rows := []uuidRow{{ID: uuid.New(), Name: "first"}}
	d := slicedriver.New(&rows, nil)
	_, err := d.Create(ctx, &uuidRow{ID: uuid.New(), Name: "with a key"}, &uuidRow{Name: "without"})
	refused("Create", err, len(rows))
	_, err = d.Upsert(ctx, &uuidRow{Name: "without"})
	refused("Upsert", err, len(rows))
	if err := d.Delete(ctx, &uuidRow{}); err == nil {
		t.Error("Delete accepted a record without a key")
	}

	texts := []textUUIDRow{{ID: uuid.New(), Name: "first"}}
	_, err = slicedriver.New(&texts, nil).Create(ctx, &textUUIDRow{Name: "without"})
	refused("Create of a model that gives its key as text", err, len(texts))

	if _, err := d.Create(ctx, &uuidRow{ID: uuid.New()}, &uuidRow{ID: uuid.New()}); err != nil || len(rows) != 3 {
		t.Errorf("records with their keys filled in: %v, %d records, want 3", err, len(rows))
	}
}
