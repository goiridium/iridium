package slicedriver_test

import (
	"context"
	"testing"

	"github.com/iridiumgo/iridium/core/driver/slicedriver"
)

type tenantRow struct {
	ID     string
	Tenant string
	Title  string
}

func (r tenantRow) GetID() string    { return r.ID }
func (r *tenantRow) SetID(id string) { r.ID = id }

// The store holds tenant B's row 1 before tenant A's row 1. Visibility was
// checked by ID, and the write went to the first row with that ID, so tenant
// A's scoped driver replaced or removed tenant B's row.
func TestScopedWritesTouchOnlyTheVisibleRowWithAnID(t *testing.T) {
	newScoped := func() (*slicedriver.SliceDriver[tenantRow], *[]tenantRow) {
		rows := []tenantRow{
			{ID: "1", Tenant: "B", Title: "B's row 1"},
			{ID: "1", Tenant: "A", Title: "A's row 1"},
			{ID: "2", Tenant: "A", Title: "A's row 2"},
		}
		scoped := slicedriver.NewSliceDriver(&rows, nil).WithGlobalQuery(func(get func(i int) *tenantRow, n int) []int {
			var visible []int
			for i := 0; i < n; i++ {
				if get(i).Tenant == "A" {
					visible = append(visible, i)
				}
			}
			return visible
		})
		return scoped, &rows
	}
	tenantBRow := func(t *testing.T, rows *[]tenantRow) (tenantRow, bool) {
		t.Helper()
		for _, row := range *rows {
			if row.Tenant == "B" {
				return row, true
			}
		}
		return tenantRow{}, false
	}

	t.Run("Update", func(t *testing.T) {
		scoped, rows := newScoped()
		if _, err := scoped.Update(context.Background(), &tenantRow{ID: "1", Tenant: "A", Title: "A's row 1, edited"}); err != nil {
			t.Fatal(err)
		}
		if row, ok := tenantBRow(t, rows); !ok || row.Title != "B's row 1" {
			t.Fatalf("tenant A's Update replaced tenant B's row; store is now %+v", *rows)
		}
	})

	t.Run("Upsert", func(t *testing.T) {
		scoped, rows := newScoped()
		if _, err := scoped.Upsert(context.Background(), &tenantRow{ID: "1", Tenant: "A", Title: "A's row 1, upserted"}); err != nil {
			t.Fatal(err)
		}
		if row, ok := tenantBRow(t, rows); !ok || row.Title != "B's row 1" {
			t.Fatalf("tenant A's Upsert replaced tenant B's row; store is now %+v", *rows)
		}
	})

	t.Run("Delete", func(t *testing.T) {
		scoped, rows := newScoped()
		if err := scoped.Delete(context.Background(), &tenantRow{ID: "1"}); err != nil {
			t.Fatal(err)
		}
		if _, ok := tenantBRow(t, rows); !ok {
			t.Fatalf("tenant A's Delete removed tenant B's row; store is now %+v", *rows)
		}
		if len(*rows) != 2 {
			t.Fatalf("store is %+v; want tenant A's row 1 gone and the other two kept", *rows)
		}
	})
}
