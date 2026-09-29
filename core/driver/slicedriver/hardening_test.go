package slicedriver_test

import (
	"context"
	"testing"

	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
)

type hardeningOwner struct {
	Rank int
	Name string
}

type hardeningMeta struct{ Label string }

type hardeningRow struct {
	ID     uint
	Owner  *hardeningOwner
	Score  *int
	Extra  any
	secret hardeningMeta
}

func queryIDs(t *testing.T, d *slicedriver.SliceDriver[hardeningRow], q driver.Query) []uint {
	t.Helper()
	if q.Limit == 0 {
		q.Limit = 100
	}
	page, err := d.Query(context.Background(), q)
	if err != nil {
		t.Fatalf("Query: %v", err)
	}
	ids := make([]uint, 0, len(page.Models))
	for _, m := range page.Models {
		ids = append(ids, m.ID)
	}
	return ids
}

func assertIDs(t *testing.T, got []uint, want ...uint) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("ids = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("ids = %v, want %v", got, want)
		}
	}
}

// A sortable relationship column (Owner.Rank) used to panic with
// "call of reflect.Value.Int on string Value" as soon as one row had a nil
// relationship, because the missing side was compared as "" against an int.
func TestSliceDriver_SortNestedIntThroughNilPointer(t *testing.T) {
	t.Parallel()
	data := []hardeningRow{
		{ID: 1, Owner: &hardeningOwner{Rank: 30}},
		{ID: 2},
		{ID: 3, Owner: &hardeningOwner{Rank: 10}},
		{ID: 4, Owner: &hardeningOwner{Rank: 20}},
	}
	d := slicedriver.NewSliceDriver(&data, nil)

	asc := queryIDs(t, d, driver.Query{Sorts: []driver.Sort{{Field: "Owner.Rank", Direction: driver.Ascending}}})
	assertIDs(t, asc, 2, 3, 4, 1)

	desc := queryIDs(t, d, driver.Query{Sorts: []driver.Sort{{Field: "Owner.Rank", Direction: driver.Descending}}})
	assertIDs(t, desc, 1, 4, 3, 2)
}

// Pointer and interface columns used to be stringified with %v, so they were
// sorted, filtered, and searched by memory address instead of by value.
func TestSliceDriver_PointerAndInterfaceColumnsUseTheirValue(t *testing.T) {
	t.Parallel()
	ten, two, big := 10, 2, 424242
	data := []hardeningRow{
		{ID: 1, Score: &ten, Extra: 10},
		{ID: 2, Score: &two, Extra: 2},
		{ID: 3},
		{ID: 4, Score: &big, Extra: 424242},
	}
	d := slicedriver.NewSliceDriver(&data, nil)

	for _, field := range []string{"Score", "Extra"} {
		t.Run(field, func(t *testing.T) {
			asc := queryIDs(t, d, driver.Query{Sorts: []driver.Sort{{Field: field, Direction: driver.Ascending}}})
			assertIDs(t, asc, 3, 2, 1, 4)

			filtered := queryIDs(t, d, driver.Query{Filters: []driver.Filter{{Name: field, Values: []string{"424242"}}}})
			assertIDs(t, filtered, 4)

			searched := queryIDs(t, d, driver.Query{Search: driver.Search{Value: "424242", Fields: []string{field}}})
			assertIDs(t, searched, 4)

			// A nil value is empty: it never satisfies a filter.
			none := queryIDs(t, d, driver.Query{Filters: []driver.Filter{{Name: field, Values: []string{"nil"}}}})
			assertIDs(t, none)
		})
	}
}

// Unexported fields cannot be read through reflection. A column or filter
// keyed on one used to panic in reflect.Value.Interface; a search or sort on
// one is now ignored, and a default filter on one is refused.
func TestSliceDriver_UnexportedFieldIsNotQueryable(t *testing.T) {
	t.Parallel()
	data := []hardeningRow{
		{ID: 2, secret: hardeningMeta{Label: "b"}},
		{ID: 1, secret: hardeningMeta{Label: "a"}},
	}
	d := slicedriver.NewSliceDriver(&data, nil)

	for _, field := range []string{"secret", "secret.Label"} {
		if _, err := d.Query(context.Background(), driver.Query{
			Filters: []driver.Filter{{Name: field, Values: []string{"zzz"}}},
			Limit:   10,
		}); err == nil {
			t.Fatalf("a filter on the unexported field %q was not refused", field)
		}

		ids := queryIDs(t, d, driver.Query{
			Search: driver.Search{Value: "a", Fields: []string{field}},
			Sorts:  []driver.Sort{{Field: field, Direction: driver.Descending}},
		})
		// The search has no readable field, so nothing matches; the point is
		// that the query returns instead of panicking.
		assertIDs(t, ids)

		sorted := queryIDs(t, d, driver.Query{Sorts: []driver.Sort{{Field: field, Direction: driver.Ascending}}})
		assertIDs(t, sorted, 1, 2) // falls through to the ID tie-breaker
	}
}

type plainNumericIDRow struct {
	ID   uint
	Name string
}

// A plain model with an integer ID (no GetID/SetID methods) reports its zero
// ID as "0", which Create treated as an explicit ID: every created row got ID
// 0, so selections, updates, and deletes hit the wrong row. Zero integer IDs
// are now "not yet assigned", as in GORM.
func TestSliceDriverAssignsIDsToZeroNumericIDs(t *testing.T) {
	var rows []plainNumericIDRow
	d := slicedriver.NewSliceDriver(&rows, nil)

	a, b := &plainNumericIDRow{Name: "a"}, &plainNumericIDRow{Name: "b"}
	if _, err := d.Create(context.Background(), a); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Create(context.Background(), b); err != nil {
		t.Fatal(err)
	}
	if a.ID != 1 || b.ID != 2 {
		t.Fatalf("created IDs = %d, %d; want 1, 2", a.ID, b.ID)
	}

	c := &plainNumericIDRow{Name: "c"}
	if _, err := d.Upsert(context.Background(), c); err != nil || c.ID != 3 {
		t.Fatalf("upserted ID = %d (err %v); want 3", c.ID, err)
	}
}

// Create with an explicit ID that already exists used to append a second row
// with the same ID. It now fails without changing the store.
func TestSliceDriverCreateRejectsDuplicateExplicitIDs(t *testing.T) {
	rows := []plainNumericIDRow{{ID: 1, Name: "existing"}}
	d := slicedriver.NewSliceDriver(&rows, nil)

	if _, err := d.Create(context.Background(), &plainNumericIDRow{ID: 1, Name: "dup"}); err == nil {
		t.Fatal("expected an error for an existing ID")
	}
	if _, err := d.Create(context.Background(),
		&plainNumericIDRow{ID: 5, Name: "x"}, &plainNumericIDRow{ID: 5, Name: "y"}); err == nil {
		t.Fatal("expected an error for a repeated ID within one call")
	}
	if len(rows) != 1 {
		t.Fatalf("failed creates changed the store: %+v", rows)
	}
	if _, err := d.Create(context.Background(), &plainNumericIDRow{ID: 7, Name: "new"}); err != nil || len(rows) != 2 {
		t.Fatalf("create with a new explicit ID: err %v, rows %+v", err, rows)
	}
}
