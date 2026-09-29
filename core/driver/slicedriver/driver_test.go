package slicedriver_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/driver/drivertest"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/network/request"
)

// -----------------------------------------------------------------------
// Shared behavioural suite - value slice variant (NewArrayDriver)
// -----------------------------------------------------------------------

func TestArrayDriver_BehaviouralSuite_ValueSlice(t *testing.T) {
	drivertest.RunBehaviouralSuite(t, func(t *testing.T) driver.IDriver[drivertest.TestModel] {
		data := make([]drivertest.TestModel, 0)
		return slicedriver.NewSliceDriver(&data, &sync.RWMutex{})
	})
}

func TestArrayDriver_ScopedSuite(t *testing.T) {
	drivertest.RunScopedSuite(t, func(t *testing.T) (driver.IDriver[drivertest.TestModel], driver.IDriver[drivertest.TestModel]) {
		data := make([]drivertest.TestModel, 0)
		mu := &sync.RWMutex{}
		scoped := slicedriver.NewSliceDriver(&data, mu).WithGlobalQuery(func(get func(i int) *drivertest.TestModel, n int) []int {
			visible := make([]int, 0, n)
			for i := 0; i < n; i++ {
				if get(i).Status == drivertest.ScopeStatus {
					visible = append(visible, i)
				}
			}
			return visible
		})
		return scoped, slicedriver.NewSliceDriver(&data, mu)
	})
}

func TestArrayDriver_CancelledContextStopsCRUD(t *testing.T) {
	data := make([]drivertest.TestModel, 0)
	d := slicedriver.NewSliceDriver(&data, &sync.RWMutex{})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := d.FindByID(ctx, "1"); !errors.Is(err, context.Canceled) {
		t.Fatalf("FindByID error = %v, want context.Canceled", err)
	}
	if _, err := d.Create(ctx, &drivertest.TestModel{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("Create error = %v, want context.Canceled", err)
	}
	if _, err := d.Update(ctx, &drivertest.TestModel{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("Update error = %v, want context.Canceled", err)
	}
	if _, err := d.Upsert(ctx, &drivertest.TestModel{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("Upsert error = %v, want context.Canceled", err)
	}
	if err := d.Delete(ctx, &drivertest.TestModel{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("Delete error = %v, want context.Canceled", err)
	}
}

// -----------------------------------------------------------------------
// Shared behavioural suite - pointer slice variant (NewPtrArrayDriver)
// -----------------------------------------------------------------------

func TestArrayDriver_BehaviouralSuite_PtrSlice(t *testing.T) {
	drivertest.RunBehaviouralSuite(t, func(t *testing.T) driver.IDriver[drivertest.TestModel] {
		data := make([]*drivertest.TestModel, 0)
		return slicedriver.NewPtrSliceDriver(&data, &sync.RWMutex{})
	})
}

// -----------------------------------------------------------------------
// Auto-increment ID assignment
// -----------------------------------------------------------------------

func TestArrayDriver_AutoIncrementID_Sequential(t *testing.T) {
	t.Parallel()
	data := make([]drivertest.TestModel, 0)
	d := slicedriver.NewSliceDriver(&data, &sync.RWMutex{})

	r1, err := d.Create(context.Background(), &drivertest.TestModel{Name: "first"})
	if err != nil {
		t.Fatalf("first Create: %v", err)
	}
	r2, err := d.Create(context.Background(), &drivertest.TestModel{Name: "second"})
	if err != nil {
		t.Fatalf("second Create: %v", err)
	}

	if r1[0].ID == 0 {
		t.Error("first ID should be non-zero")
	}
	if r2[0].ID == 0 {
		t.Error("second ID should be non-zero")
	}
	if r2[0].ID != r1[0].ID+1 {
		t.Errorf("expected monotonically increasing IDs: got %d then %d", r1[0].ID, r2[0].ID)
	}
}

func TestArrayDriver_AutoIncrementID_ContinuesFromPreExistingData(t *testing.T) {
	t.Parallel()
	// Seed data with ID=5.
	existing := []drivertest.TestModel{{ID: 5, Name: "pre-existing"}}
	d := slicedriver.NewSliceDriver(&existing, &sync.RWMutex{})

	// nextID should resume from 6.
	r, err := d.Create(context.Background(), &drivertest.TestModel{Name: "new"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if r[0].ID != 6 {
		t.Errorf("expected ID 6 after pre-existing max 5, got %d", r[0].ID)
	}
}

func TestArrayDriver_AutoIncrementID_ExplicitIDUpdatesCounter(t *testing.T) {
	t.Parallel()
	data := make([]drivertest.TestModel, 0)
	d := slicedriver.NewSliceDriver(&data, &sync.RWMutex{})

	// Create with an explicit ID.
	_, err := d.Create(context.Background(), &drivertest.TestModel{ID: 10, Name: "explicit"})
	if err != nil {
		t.Fatalf("Create with explicit ID: %v", err)
	}
	// Next auto-assigned ID must be > 10.
	r, err := d.Create(context.Background(), &drivertest.TestModel{Name: "auto"})
	if err != nil {
		t.Fatalf("Create after explicit ID: %v", err)
	}
	if r[0].ID <= 10 {
		t.Errorf("expected ID > 10 after explicit ID 10, got %d", r[0].ID)
	}
}

func TestArrayDriver_AutoIncrementID_UpsertUpdatesCounter(t *testing.T) {
	t.Parallel()
	data := make([]drivertest.TestModel, 0)
	d := slicedriver.NewSliceDriver(&data, &sync.RWMutex{})

	// Upsert with an explicit large ID.
	_, err := d.Upsert(context.Background(), &drivertest.TestModel{ID: 50, Name: "upserted"})
	if err != nil {
		t.Fatalf("Upsert with explicit ID: %v", err)
	}
	// Next auto-assigned ID must be > 50.
	r, err := d.Create(context.Background(), &drivertest.TestModel{Name: "after-upsert"})
	if err != nil {
		t.Fatalf("Create after Upsert: %v", err)
	}
	if r[0].ID <= 50 {
		t.Errorf("expected ID > 50 after Upsert with ID 50, got %d", r[0].ID)
	}
}

func TestArrayDriver_AutoIncrementID_BulkCreateAssignsConsecutive(t *testing.T) {
	t.Parallel()
	data := make([]drivertest.TestModel, 0)
	d := slicedriver.NewSliceDriver(&data, &sync.RWMutex{})

	results, err := d.Create(context.Background(),
		&drivertest.TestModel{Name: "A"},
		&drivertest.TestModel{Name: "B"},
		&drivertest.TestModel{Name: "C"},
	)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	for i := 1; i < len(results); i++ {
		if results[i].ID != results[i-1].ID+1 {
			t.Errorf("expected consecutive IDs: results[%d].ID=%d, results[%d].ID=%d",
				i-1, results[i-1].ID, i, results[i].ID)
		}
	}
}

// -----------------------------------------------------------------------
// Value slice vs pointer slice parity
// -----------------------------------------------------------------------

func TestArrayDriver_ValueSlice_PtrSlice_Parity(t *testing.T) {
	t.Parallel()

	for _, name := range []string{"value-slice", "ptr-slice"} {
		name := name
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var d driver.IDriver[drivertest.TestModel]
			if name == "value-slice" {
				data := make([]drivertest.TestModel, 0)
				d = slicedriver.NewSliceDriver(&data, &sync.RWMutex{})
			} else {
				data := make([]*drivertest.TestModel, 0)
				d = slicedriver.NewPtrSliceDriver(&data, &sync.RWMutex{})
			}

			created, err := d.Create(context.Background(), &drivertest.TestModel{Name: "item", Score: 7})
			if err != nil {
				t.Fatalf("Create: %v", err)
			}
			id := fmt.Sprint(created[0].ID)

			found, err := d.FindByID(context.Background(), id)
			if err != nil {
				t.Fatalf("FindByID: %v", err)
			}
			if found.Name != "item" {
				t.Errorf("Name: expected %q, got %q", "item", found.Name)
			}
		})
	}
}

// -----------------------------------------------------------------------
// GlobalQuery filtering
// -----------------------------------------------------------------------

func TestArrayDriver_GlobalQuery_FiltersIndices(t *testing.T) {
	t.Parallel()
	data := make([]drivertest.TestModel, 0)
	d := slicedriver.NewSliceDriver(&data, &sync.RWMutex{})

	_, err := d.Create(context.Background(),
		&drivertest.TestModel{Name: "low", Score: 1},
		&drivertest.TestModel{Name: "mid", Score: 5},
		&drivertest.TestModel{Name: "high", Score: 10},
	)
	if err != nil {
		t.Fatalf("Create seed: %v", err)
	}

	// Only expose items with Score >= 5.
	d.WithGlobalQuery(func(get func(i int) *drivertest.TestModel, n int) []int {
		var result []int
		for i := 0; i < n; i++ {
			item := get(i)
			if item != nil && item.Score >= 5 {
				result = append(result, i)
			}
		}
		return result
	})

	res, err := drivertest.ListQuery(d,
		drivertest.Cols[drivertest.TestModel](drivertest.Col[drivertest.TestModel]("Name")),
		nil,
		drivertest.DefaultCtx(),
	)
	if err != nil {
		t.Fatalf("ListQuery with GlobalQuery: %v", err)
	}
	if res.Count != 2 {
		t.Errorf("expected 2 rows after GlobalQuery (Score>=5), got %d", res.Count)
	}
	for _, row := range res.Rows {
		if row.Model.Score < 5 {
			t.Errorf("GlobalQuery leaked row with Score=%d", row.Model.Score)
		}
	}
}

func TestArrayDriver_GlobalQuery_ScopesRecordOperations(t *testing.T) {
	t.Parallel()
	data := make([]drivertest.TestModel, 0)
	d := slicedriver.NewSliceDriver(&data, &sync.RWMutex{})

	created, err := d.Create(
		context.Background(),
		&drivertest.TestModel{Name: "hidden", Score: 1},
		&drivertest.TestModel{Name: "visible", Score: 10},
	)
	if err != nil {
		t.Fatalf("Create seed: %v", err)
	}

	d = d.WithGlobalQuery(func(get func(i int) *drivertest.TestModel, n int) []int {
		indices := make([]int, 0, n)
		for i := 0; i < n; i++ {
			if get(i).Score >= 5 {
				indices = append(indices, i)
			}
		}
		return indices
	})

	hidden := created[0]
	hidden.Name = "should-not-update"
	if _, err := d.FindByID(context.Background(), fmt.Sprint(hidden.ID)); err == nil {
		t.Fatal("expected hidden record lookup to fail")
	}
	if _, err := d.Update(context.Background(), hidden); err == nil {
		t.Fatal("expected hidden record update to fail")
	}
	if err := d.Delete(context.Background(), hidden); err != nil {
		t.Fatalf("hidden delete should be a scoped no-op: %v", err)
	}

	stored, err := d.FindByID(context.Background(), fmt.Sprint(created[1].ID))
	if err != nil {
		t.Fatalf("visible record lookup: %v", err)
	}
	stored.Name = "updated"
	if _, err := d.Update(context.Background(), stored); err != nil {
		t.Fatalf("visible record update: %v", err)
	}
	if err := d.Delete(context.Background(), stored); err != nil {
		t.Fatalf("visible record delete: %v", err)
	}

	if _, err := d.FindByID(context.Background(), fmt.Sprint(hidden.ID)); err == nil {
		t.Fatal("hidden record should remain unavailable after delete")
	}
}

func TestArrayDriver_QueryConfigurationDoesNotUseDataMutex(t *testing.T) {
	data := make([]drivertest.TestModel, 0)
	dataMu := &sync.RWMutex{}
	d := slicedriver.NewSliceDriver(&data, dataMu)

	dataMu.Lock()
	defer dataMu.Unlock()

	configured := make(chan struct{}, 1)
	go func() {
		d.WithGlobalQuery(func(_ func(i int) *drivertest.TestModel, _ int) []int {
			return nil
		})
		configured <- struct{}{}
	}()

	select {
	case <-configured:
	case <-time.After(time.Second):
		t.Fatal("query configuration blocked on the backing data mutex")
	}
}

func TestArrayDriver_GlobalQuery_EmptyResult(t *testing.T) {
	t.Parallel()
	data := make([]drivertest.TestModel, 0)
	d := slicedriver.NewSliceDriver(&data, &sync.RWMutex{})

	_, err := d.Create(context.Background(), &drivertest.TestModel{Name: "item"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	// GlobalQuery that hides everything.
	d = d.WithGlobalQuery(func(_ func(i int) *drivertest.TestModel, _ int) []int {
		return []int{}
	})

	res, err := drivertest.ListQuery(d,
		drivertest.Cols[drivertest.TestModel](drivertest.Col[drivertest.TestModel]("Name")),
		nil,
		drivertest.DefaultCtx(),
	)
	if err != nil {
		t.Fatalf("ListQuery: %v", err)
	}
	if res.Count != 0 {
		t.Errorf("expected 0 rows when GlobalQuery returns empty, got %d", res.Count)
	}
}

func TestArrayDriver_GlobalQuery_CombinesWithSearch(t *testing.T) {
	t.Parallel()
	data := make([]drivertest.TestModel, 0)
	d := slicedriver.NewSliceDriver(&data, &sync.RWMutex{})

	_, err := d.Create(context.Background(),
		&drivertest.TestModel{Name: "Alice", Score: 10},
		&drivertest.TestModel{Name: "Alpha", Score: 0},
		&drivertest.TestModel{Name: "Bob", Score: 20},
	)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	// GlobalQuery: Score > 0 (excludes "Alpha").
	d = d.WithGlobalQuery(func(get func(i int) *drivertest.TestModel, n int) []int {
		var out []int
		for i := 0; i < n; i++ {
			if item := get(i); item != nil && item.Score > 0 {
				out = append(out, i)
			}
		}
		return out
	})

	// Search for "Al" - "Alice" matches but "Alpha" is excluded by GlobalQuery.
	res, err := drivertest.ListQuery(d,
		drivertest.Cols[drivertest.TestModel](drivertest.SearchableCol[drivertest.TestModel]("Name")),
		nil,
		drivertest.NewCtx(request.TableRequest{Page: 1, PerPage: 10, Search: "Al"}),
	)
	if err != nil {
		t.Fatalf("ListQuery: %v", err)
	}
	if res.Count != 1 {
		t.Errorf("expected 1 row (Alice only), got %d", res.Count)
	}
	if len(res.Rows) > 0 && res.Rows[0].Model.Name != "Alice" {
		t.Errorf("expected Alice, got %q", res.Rows[0].Model.Name)
	}
}

// -----------------------------------------------------------------------
// Default field-based filter (array-specific default behaviour)
// -----------------------------------------------------------------------

func TestArrayDriver_DefaultFilter_ExactValue(t *testing.T) {
	t.Parallel()
	data := make([]drivertest.TestModel, 0)
	d := slicedriver.NewSliceDriver(&data, &sync.RWMutex{})

	_, err := d.Create(context.Background(),
		&drivertest.TestModel{Name: "Alice", Status: "active"},
		&drivertest.TestModel{Name: "Bob", Status: "inactive"},
		&drivertest.TestModel{Name: "Carol", Status: "active"},
	)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	res, err := drivertest.ListQuery(d,
		drivertest.Cols[drivertest.TestModel](
			drivertest.Col[drivertest.TestModel]("Name"),
			drivertest.Col[drivertest.TestModel]("Status"),
		),
		drivertest.Filters[drivertest.TestModel](
			&drivertest.TestFilter[drivertest.TestModel]{Key: "Status"},
		),
		drivertest.NewCtx(request.TableRequest{
			Page:    1,
			PerPage: 10,
			Filters: []request.TableFilter{
				{Name: "Status", Values: []string{"active"}},
			},
		}),
	)
	if err != nil {
		t.Fatalf("ListQuery with default filter: %v", err)
	}
	// A filter value is compared whole: "active" does not match "inactive".
	if res.Count != 2 {
		t.Errorf("expected the 2 active rows, got %d", res.Count)
	}
}

func TestArrayDriver_DefaultFilter_NoMatchReturnsZero(t *testing.T) {
	t.Parallel()
	data := make([]drivertest.TestModel, 0)
	d := slicedriver.NewSliceDriver(&data, &sync.RWMutex{})

	_, err := d.Create(context.Background(), &drivertest.TestModel{Name: "Alice", Status: "open"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	res, err := drivertest.ListQuery(d,
		drivertest.Cols[drivertest.TestModel](
			drivertest.Col[drivertest.TestModel]("Name"),
			drivertest.Col[drivertest.TestModel]("Status"),
		),
		drivertest.Filters[drivertest.TestModel](
			&drivertest.TestFilter[drivertest.TestModel]{Key: "Status"},
		),
		drivertest.NewCtx(request.TableRequest{
			Page:    1,
			PerPage: 10,
			Filters: []request.TableFilter{
				{Name: "Status", Values: []string{"ZZZNOMATCH"}},
			},
		}),
	)
	if err != nil {
		t.Fatalf("ListQuery: %v", err)
	}
	if res.Count != 0 {
		t.Errorf("expected 0 rows for no-match filter, got %d", res.Count)
	}
}

func TestArrayDriver_DefaultFilter_EmptyValueSkipped(t *testing.T) {
	t.Parallel()
	data := make([]drivertest.TestModel, 0)
	d := slicedriver.NewSliceDriver(&data, &sync.RWMutex{})

	_, err := d.Create(context.Background(),
		&drivertest.TestModel{Name: "A"},
		&drivertest.TestModel{Name: "B"},
	)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	// An empty filter value should be ignored, returning all rows.
	res, err := drivertest.ListQuery(d,
		drivertest.Cols[drivertest.TestModel](
			drivertest.Col[drivertest.TestModel]("Name"),
			drivertest.Col[drivertest.TestModel]("Status"),
		),
		drivertest.Filters[drivertest.TestModel](
			&drivertest.TestFilter[drivertest.TestModel]{Key: "Status"},
		),
		drivertest.NewCtx(request.TableRequest{
			Page:    1,
			PerPage: 10,
			Filters: []request.TableFilter{
				{Name: "Status"},
			},
		}),
	)
	if err != nil {
		t.Fatalf("ListQuery: %v", err)
	}
	if res.Count != 2 {
		t.Errorf("expected 2 rows (empty filter ignored), got %d", res.Count)
	}
}

// -----------------------------------------------------------------------
// Custom filter callback
// -----------------------------------------------------------------------

func TestArrayDriver_CustomFilterCallback(t *testing.T) {
	t.Parallel()
	data := make([]drivertest.TestModel, 0)
	d := slicedriver.NewSliceDriver(&data, &sync.RWMutex{})

	_, err := d.Create(context.Background(),
		&drivertest.TestModel{Name: "A", Score: 5},
		&drivertest.TestModel{Name: "B", Score: 15},
		&drivertest.TestModel{Name: "C", Score: 25},
	)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	callbackRuns := 0
	d = d.WithFilter("ScoreAbove", func(data *drivertest.TestModel, _ driver.Filter) bool {
		callbackRuns++
		return data.Score > 10
	})
	filters := drivertest.Filters[drivertest.TestModel](
		&drivertest.TestFilter[drivertest.TestModel]{
			Key: "ScoreAbove",
		},
	)

	res, err := drivertest.ListQuery(d,
		drivertest.Cols[drivertest.TestModel](drivertest.Col[drivertest.TestModel]("Name")),
		filters,
		drivertest.NewCtx(request.TableRequest{
			Page:    1,
			PerPage: 10,
			Filters: []request.TableFilter{{Name: "ScoreAbove", Values: []string{"yes"}}},
		}),
	)
	if err != nil {
		t.Fatalf("ListQuery with custom filter: %v", err)
	}
	if callbackRuns == 0 {
		t.Error("expected custom filter callback to be invoked")
	}
	if res.Count != 2 {
		t.Errorf("expected 2 rows with Score>10, got %d", res.Count)
	}
}

// A filter that is neither a field of the model nor registered with
// WithFilter is refused: leaving it out would show every row as if filtered.
func TestArrayDriver_FilterWithoutFieldOrCallbackIsRefused(t *testing.T) {
	t.Parallel()
	data := make([]drivertest.TestModel, 0)
	d := slicedriver.NewSliceDriver(&data, &sync.RWMutex{})

	_, err := d.Create(context.Background(),
		&drivertest.TestModel{Name: "A"},
		&drivertest.TestModel{Name: "B"},
	)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	filters := drivertest.Filters[drivertest.TestModel](
		&drivertest.TestFilter[drivertest.TestModel]{
			Key: "Date",
		},
	)
	res, err := drivertest.ListQuery(d,
		drivertest.Cols[drivertest.TestModel](drivertest.Col[drivertest.TestModel]("Name")),
		filters,
		drivertest.NewCtx(request.TableRequest{
			Page:    1,
			PerPage: 10,
			Filters: []request.TableFilter{
				{Name: "Date", Values: []string{"2026-07-09"}},
			},
		}),
	)
	if err == nil {
		t.Fatalf("a filter without a field or callback was not refused: %d rows", res.Count)
	}
}

// A custom filter runs only when the filter has a value, as in the GORM
// driver.
func TestArrayDriver_CustomFilterSkippedWithoutValues(t *testing.T) {
	t.Parallel()
	data := []drivertest.TestModel{{ID: 1, Name: "A"}, {ID: 2, Name: "B"}}
	d := slicedriver.NewSliceDriver(&data, nil)
	runs := 0
	d.WithFilter("Status", func(*drivertest.TestModel, driver.Filter) bool {
		runs++
		return false
	})
	page, err := d.Query(context.Background(), driver.Query{Filters: []driver.Filter{{Name: "Status"}}, Limit: 10})
	if err != nil {
		t.Fatalf("Query: %v", err)
	}
	if runs != 0 || len(page.Models) != 2 {
		t.Fatalf("a filter without values ran its callback %d times and left %d rows", runs, len(page.Models))
	}
}

// -----------------------------------------------------------------------
// Sort preserves insertion order when direction is SortDirectionNone
// -----------------------------------------------------------------------

func TestArrayDriver_Sort_NonePreservesInsertionOrder(t *testing.T) {
	t.Parallel()
	data := make([]drivertest.TestModel, 0)
	d := slicedriver.NewSliceDriver(&data, &sync.RWMutex{})

	_, err := d.Create(context.Background(),
		&drivertest.TestModel{Name: "C"},
		&drivertest.TestModel{Name: "A"},
		&drivertest.TestModel{Name: "B"},
	)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	res, err := drivertest.ListQuery(d,
		drivertest.Cols[drivertest.TestModel](drivertest.SortableCol[drivertest.TestModel]("Name")),
		nil,
		drivertest.NewCtx(request.TableRequest{
			Page:    1,
			PerPage: 10,
			Sort:    []request.TableSort{{Column: "Name", Direction: enum.SortDirectionNone}},
		}),
	)
	if err != nil {
		t.Fatalf("ListQuery: %v", err)
	}
	// No sort applied - insertion order must be preserved.
	want := []string{"C", "A", "B"}
	for i, name := range want {
		if res.Rows[i].Model.Name != name {
			t.Errorf("row[%d]: expected %q, got %q", i, name, res.Rows[i].Model.Name)
		}
	}
}

// -----------------------------------------------------------------------
// Default sort: numeric coercion
//
// Regression: previously the array driver always stringified field values
// before comparing, so a numeric column (Score=2 vs Score=10) sorted as
// "10" < "2" lexicographically. Pin numeric ordering for the typed-int
// case AND for the string-that-looks-like-a-number case (digits-only
// strings should sort numerically when both sides parse cleanly).
// -----------------------------------------------------------------------

func TestArrayDriver_DefaultSort_IntColumnSortsNumerically(t *testing.T) {
	t.Parallel()
	data := make([]drivertest.TestModel, 0)
	d := slicedriver.NewSliceDriver(&data, &sync.RWMutex{})

	_, err := d.Create(context.Background(),
		&drivertest.TestModel{Name: "A", Score: 2},
		&drivertest.TestModel{Name: "B", Score: 10},
		&drivertest.TestModel{Name: "C", Score: 1},
	)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	res, err := drivertest.ListQuery(d,
		drivertest.Cols[drivertest.TestModel](drivertest.SortableCol[drivertest.TestModel]("Score")),
		nil,
		drivertest.NewCtx(request.TableRequest{
			Page:    1,
			PerPage: 10,
			Sort:    []request.TableSort{{Column: "Score", Direction: enum.SortDirectionAscending}},
		}),
	)
	if err != nil {
		t.Fatalf("ListQuery: %v", err)
	}
	// Expect numeric order: 1, 2, 10. String-sort would have given
	// "1", "10", "2" which would surface as Name=C, Name=B, Name=A -
	// the exact bug this guards against.
	want := []string{"C", "A", "B"}
	for i, name := range want {
		if res.Rows[i].Model.Name != name {
			t.Errorf("row[%d]: expected %q, got %q (string sort would have given Name=%q)",
				i, name, res.Rows[i].Model.Name,
				[]string{"C", "B", "A"}[i])
		}
	}
}

func TestArrayDriver_DefaultSort_StringColumnCoercesToNumberWhenPossible(t *testing.T) {
	t.Parallel()
	data := make([]drivertest.TestModel, 0)
	d := slicedriver.NewSliceDriver(&data, &sync.RWMutex{})

	// Status holds digit-only strings - both sides parse cleanly as
	// numbers, so the user expects numeric ordering even though the
	// underlying type is text.
	_, err := d.Create(context.Background(),
		&drivertest.TestModel{Name: "A", Status: "9"},
		&drivertest.TestModel{Name: "B", Status: "100"},
		&drivertest.TestModel{Name: "C", Status: "20"},
	)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	res, err := drivertest.ListQuery(d,
		drivertest.Cols[drivertest.TestModel](drivertest.SortableCol[drivertest.TestModel]("Status")),
		nil,
		drivertest.NewCtx(request.TableRequest{
			Page:    1,
			PerPage: 10,
			Sort:    []request.TableSort{{Column: "Status", Direction: enum.SortDirectionAscending}},
		}),
	)
	if err != nil {
		t.Fatalf("ListQuery: %v", err)
	}
	// Expect numeric: 9 (A), 20 (C), 100 (B). String sort would give
	// "100" < "20" < "9" → B, C, A.
	want := []string{"A", "C", "B"}
	for i, name := range want {
		if res.Rows[i].Model.Name != name {
			t.Errorf("row[%d]: expected %q, got %q", i, name, res.Rows[i].Model.Name)
		}
	}
}

func TestArrayDriver_DefaultSort_StringColumnFallsBackToLexicographic(t *testing.T) {
	t.Parallel()
	data := make([]drivertest.TestModel, 0)
	d := slicedriver.NewSliceDriver(&data, &sync.RWMutex{})

	// Mix numeric and non-numeric strings - coercion should NOT kick
	// in (one side fails ParseFloat) so we want plain lexicographic.
	_, err := d.Create(context.Background(),
		&drivertest.TestModel{Name: "A", Status: "banana"},
		&drivertest.TestModel{Name: "B", Status: "apple"},
		&drivertest.TestModel{Name: "C", Status: "cherry"},
	)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	res, err := drivertest.ListQuery(d,
		drivertest.Cols[drivertest.TestModel](drivertest.SortableCol[drivertest.TestModel]("Status")),
		nil,
		drivertest.NewCtx(request.TableRequest{
			Page:    1,
			PerPage: 10,
			Sort:    []request.TableSort{{Column: "Status", Direction: enum.SortDirectionAscending}},
		}),
	)
	if err != nil {
		t.Fatalf("ListQuery: %v", err)
	}
	want := []string{"B", "A", "C"} // apple, banana, cherry
	for i, name := range want {
		if res.Rows[i].Model.Name != name {
			t.Errorf("row[%d]: expected %q, got %q", i, name, res.Rows[i].Model.Name)
		}
	}
}

// -----------------------------------------------------------------------
// Custom sort callback
// -----------------------------------------------------------------------

func TestArrayDriver_CustomSortCallback_InvokedAndOverridesDefault(t *testing.T) {
	t.Parallel()
	data := make([]drivertest.TestModel, 0)
	d := slicedriver.NewSliceDriver(&data, &sync.RWMutex{})

	_, err := d.Create(context.Background(),
		&drivertest.TestModel{Name: "A", Score: 3},
		&drivertest.TestModel{Name: "B", Score: 1},
		&drivertest.TestModel{Name: "C", Score: 2},
	)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	callbackInvoked := false
	col := &drivertest.TestColumn[drivertest.TestModel]{
		Key:      "Name",
		Sortable: true,
	}
	d = d.WithSort("Name", func(a, b *drivertest.TestModel, _ driver.Sort) bool {
		callbackInvoked = true
		return a.Score < b.Score
	})

	res, err := drivertest.ListQuery(d,
		[]*drivertest.TestColumn[drivertest.TestModel]{col},
		nil,
		drivertest.NewCtx(request.TableRequest{
			Page:    1,
			PerPage: 10,
			Sort:    []request.TableSort{{Column: "Name", Direction: enum.SortDirectionAscending}},
		}),
	)
	if err != nil {
		t.Fatalf("ListQuery with custom sort: %v", err)
	}
	if !callbackInvoked {
		t.Error("expected custom sort callback to be invoked")
	}
	// Verify sorted by Score: B(1), C(2), A(3).
	want := []string{"B", "C", "A"}
	for i, name := range want {
		if res.Rows[i].Model.Name != name {
			t.Errorf("custom sort row[%d]: expected %q, got %q", i, name, res.Rows[i].Model.Name)
		}
	}
}

// -----------------------------------------------------------------------
// Nested struct field access (relationship-like for array driver)
// -----------------------------------------------------------------------

func TestArrayDriver_NestedStruct_ListQueryAccessesNestedField(t *testing.T) {
	t.Parallel()
	data := []drivertest.TestModelWithUser{
		{ID: 1, Title: "Doc1", User: drivertest.TestUser{ID: 10, Name: "Alice"}},
		{ID: 2, Title: "Doc2", User: drivertest.TestUser{ID: 20, Name: "Bob"}},
	}
	d := slicedriver.NewSliceDriver(&data, &sync.RWMutex{})

	// "User.Name" traverses the nested struct field.
	res, err := drivertest.ListQuery(d,
		drivertest.Cols[drivertest.TestModelWithUser](
			drivertest.Col[drivertest.TestModelWithUser]("Title"),
			drivertest.Col[drivertest.TestModelWithUser]("User.Name"),
		),
		nil,
		drivertest.DefaultCtx(),
	)
	if err != nil {
		t.Fatalf("ListQuery with nested field: %v", err)
	}
	if res.Count != 2 {
		t.Fatalf("expected 2 rows, got %d", res.Count)
	}
	// Verify the nested field value is resolved in row data.
	if res.Rows[0].Model.User.Name != "Alice" {
		t.Errorf("row 0 User.Name: expected %q, got %q", "Alice", res.Rows[0].Model.User.Name)
	}
	if res.Rows[1].Model.User.Name != "Bob" {
		t.Errorf("row 1 User.Name: expected %q, got %q", "Bob", res.Rows[1].Model.User.Name)
	}
}

func TestArrayDriver_NestedStruct_SearchOnNestedField(t *testing.T) {
	t.Parallel()
	data := []drivertest.TestModelWithUser{
		{ID: 1, Title: "Doc1", User: drivertest.TestUser{ID: 10, Name: "Alice"}},
		{ID: 2, Title: "Doc2", User: drivertest.TestUser{ID: 20, Name: "Bob"}},
	}
	d := slicedriver.NewSliceDriver(&data, &sync.RWMutex{})

	// Search on the nested "User.Name" field.
	res, err := drivertest.ListQuery(d,
		drivertest.Cols[drivertest.TestModelWithUser](
			drivertest.Col[drivertest.TestModelWithUser]("Title"),
			drivertest.SearchableCol[drivertest.TestModelWithUser]("User.Name"),
		),
		nil,
		drivertest.NewCtx(request.TableRequest{Page: 1, PerPage: 10, Search: "Alice"}),
	)
	if err != nil {
		t.Fatalf("ListQuery: %v", err)
	}
	if res.Count != 1 {
		t.Errorf("expected 1 row searching for Alice, got %d", res.Count)
	}
}

func TestArrayDriver_NestedStruct_SortOnNestedField(t *testing.T) {
	t.Parallel()
	data := []drivertest.TestModelWithUser{
		{ID: 1, Title: "Doc1", User: drivertest.TestUser{ID: 10, Name: "Zara"}},
		{ID: 2, Title: "Doc2", User: drivertest.TestUser{ID: 20, Name: "Alice"}},
		{ID: 3, Title: "Doc3", User: drivertest.TestUser{ID: 30, Name: "Mika"}},
	}
	d := slicedriver.NewSliceDriver(&data, &sync.RWMutex{})

	res, err := drivertest.ListQuery(d,
		drivertest.Cols[drivertest.TestModelWithUser](
			drivertest.Col[drivertest.TestModelWithUser]("Title"),
			drivertest.SortableCol[drivertest.TestModelWithUser]("User.Name"),
		),
		nil,
		drivertest.NewCtx(request.TableRequest{
			Page:    1,
			PerPage: 10,
			Sort:    []request.TableSort{{Column: "User.Name", Direction: enum.SortDirectionAscending}},
		}),
	)
	if err != nil {
		t.Fatalf("ListQuery sort nested: %v", err)
	}
	// Ascending: Alice, Mika, Zara.
	want := []string{"Alice", "Mika", "Zara"}
	for i, name := range want {
		if res.Rows[i].Model.User.Name != name {
			t.Errorf("sort nested row[%d]: expected %q, got %q", i, name, res.Rows[i].Model.User.Name)
		}
	}
}

func TestArrayDriver_NestedStruct_AnonymousNestedStruct(t *testing.T) {
	t.Parallel()
	data := []drivertest.TestModelWithNested{
		{ID: 1, Title: "Doc1"},
		{ID: 2, Title: "Doc2"},
	}
	data[0].Author.FirstName = "Jane"
	data[0].Author.LastName = "Doe"
	data[1].Author.FirstName = "John"
	data[1].Author.LastName = "Smith"

	d := slicedriver.NewSliceDriver(&data, &sync.RWMutex{})

	res, err := drivertest.ListQuery(d,
		drivertest.Cols[drivertest.TestModelWithNested](
			drivertest.Col[drivertest.TestModelWithNested]("Title"),
			drivertest.Col[drivertest.TestModelWithNested]("Author.FirstName"),
		),
		nil,
		drivertest.DefaultCtx(),
	)
	if err != nil {
		t.Fatalf("ListQuery: %v", err)
	}
	if res.Count != 2 {
		t.Fatalf("expected 2 rows, got %d", res.Count)
	}
	if res.Rows[0].Model.Author.FirstName != "Jane" {
		t.Errorf("expected FirstName %q, got %q", "Jane", res.Rows[0].Model.Author.FirstName)
	}
}

// -----------------------------------------------------------------------
// Relationship column helper (GetRelationshipName on columns)
// -----------------------------------------------------------------------

func TestArrayDriver_RelCol_RelationshipNamePassedThrough(t *testing.T) {
	t.Parallel()
	col := drivertest.RelCol[drivertest.TestModelWithUser]("User.Name", "User")
	if col.GetRelationshipName() != "User" {
		t.Errorf("expected relationship name %q, got %q", "User", col.GetRelationshipName())
	}
	if col.GetKey() != "User.Name" {
		t.Errorf("expected key %q, got %q", "User.Name", col.GetKey())
	}
}

// -----------------------------------------------------------------------
// Concurrency
// -----------------------------------------------------------------------

func TestArrayDriver_Concurrency_ConcurrentCreates(t *testing.T) {
	t.Parallel()
	data := make([]drivertest.TestModel, 0)
	d := slicedriver.NewSliceDriver(&data, &sync.RWMutex{})

	const goroutines = 50
	errc := make(chan error, goroutines)
	var wg sync.WaitGroup

	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		i := i
		go func() {
			defer wg.Done()
			_, err := d.Create(context.Background(), &drivertest.TestModel{Name: fmt.Sprintf("user%d", i)})
			if err != nil {
				errc <- err
			}
		}()
	}
	wg.Wait()
	close(errc)

	for err := range errc {
		t.Errorf("concurrent Create error: %v", err)
	}

	res, err := drivertest.ListQuery(d,
		drivertest.Cols[drivertest.TestModel](drivertest.Col[drivertest.TestModel]("Name")),
		nil,
		drivertest.NewCtx(request.TableRequest{Page: 1, PerPage: goroutines + 10}),
	)
	if err != nil {
		t.Fatalf("ListQuery after concurrent creates: %v", err)
	}
	if res.Count != goroutines {
		t.Errorf("expected %d items after concurrent creates, got %d", goroutines, res.Count)
	}
}

func TestArrayDriver_Concurrency_ConcurrentReadsAndWrites(t *testing.T) {
	t.Parallel()
	data := make([]drivertest.TestModel, 0)
	d := slicedriver.NewSliceDriver(&data, &sync.RWMutex{})

	// Pre-seed 10 items.
	for i := 0; i < 10; i++ {
		if _, err := d.Create(context.Background(), &drivertest.TestModel{Name: fmt.Sprintf("seed%d", i)}); err != nil {
			t.Fatalf("seed Create: %v", err)
		}
	}

	const writers = 20
	const readers = 20
	errc := make(chan error, writers+readers)
	var wg sync.WaitGroup

	for i := 0; i < writers; i++ {
		wg.Add(1)
		i := i
		go func() {
			defer wg.Done()
			_, err := d.Create(context.Background(), &drivertest.TestModel{Name: fmt.Sprintf("write%d", i)})
			if err != nil {
				errc <- err
			}
		}()
	}

	for i := 0; i < readers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := drivertest.ListQuery(d,
				drivertest.Cols[drivertest.TestModel](drivertest.Col[drivertest.TestModel]("Name")),
				nil,
				drivertest.NewCtx(request.TableRequest{Page: 1, PerPage: 100}),
			)
			if err != nil {
				errc <- err
			}
		}()
	}
	wg.Wait()
	close(errc)

	for err := range errc {
		t.Errorf("concurrent read/write error: %v", err)
	}
}

func TestArrayDriver_Concurrency_ConcurrentDeletes(t *testing.T) {
	t.Parallel()
	data := make([]drivertest.TestModel, 0)
	d := slicedriver.NewSliceDriver(&data, &sync.RWMutex{})

	const count = 30
	created, err := func() ([]*drivertest.TestModel, error) {
		var items []*drivertest.TestModel
		for i := 0; i < count; i++ {
			items = append(items, &drivertest.TestModel{Name: fmt.Sprintf("item%d", i)})
		}
		return d.Create(context.Background(), items...)
	}()
	if err != nil {
		t.Fatalf("bulk Create: %v", err)
	}

	errc := make(chan error, count)
	var wg sync.WaitGroup
	for _, item := range created {
		wg.Add(1)
		item := item
		go func() {
			defer wg.Done()
			if err := d.Delete(context.Background(), item); err != nil {
				errc <- err
			}
		}()
	}
	wg.Wait()
	close(errc)

	for err := range errc {
		t.Errorf("concurrent Delete error: %v", err)
	}

	res, err := drivertest.ListQuery(d,
		drivertest.Cols[drivertest.TestModel](drivertest.Col[drivertest.TestModel]("Name")),
		nil,
		drivertest.NewCtx(request.TableRequest{Page: 1, PerPage: count + 10}),
	)
	if err != nil {
		t.Fatalf("ListQuery after concurrent deletes: %v", err)
	}
	if res.Count != 0 {
		t.Errorf("expected 0 items after concurrent deletes, got %d", res.Count)
	}
}

func TestArrayDriver_Concurrency_UniqueIDs(t *testing.T) {
	t.Parallel()
	data := make([]drivertest.TestModel, 0)
	d := slicedriver.NewSliceDriver(&data, &sync.RWMutex{})

	const goroutines = 100
	ids := make(chan uint, goroutines)
	errc := make(chan error, goroutines)
	var wg sync.WaitGroup

	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r, err := d.Create(context.Background(), &drivertest.TestModel{Name: "concurrent"})
			if err != nil {
				errc <- err
				return
			}
			ids <- r[0].ID
		}()
	}
	wg.Wait()
	close(ids)
	close(errc)

	for err := range errc {
		t.Errorf("Create error: %v", err)
	}

	seen := make(map[uint]struct{}, goroutines)
	for id := range ids {
		if _, dup := seen[id]; dup {
			t.Errorf("duplicate ID %d assigned to two concurrent creates", id)
		}
		seen[id] = struct{}{}
	}
}

func TestArrayDriver_Concurrency_MixedOperations(t *testing.T) {
	t.Parallel()
	data := make([]drivertest.TestModel, 0)
	d := slicedriver.NewSliceDriver(&data, &sync.RWMutex{})

	// Pre-seed.
	seeds, err := d.Create(context.Background(),
		&drivertest.TestModel{Name: "s1", Score: 1},
		&drivertest.TestModel{Name: "s2", Score: 2},
		&drivertest.TestModel{Name: "s3", Score: 3},
		&drivertest.TestModel{Name: "s4", Score: 4},
		&drivertest.TestModel{Name: "s5", Score: 5},
	)
	if err != nil {
		t.Fatalf("seed: %v", err)
	}

	const ops = 40
	errc := make(chan error, ops*3)
	var wg sync.WaitGroup

	// Concurrent creates
	for i := 0; i < ops; i++ {
		wg.Add(1)
		i := i
		go func() {
			defer wg.Done()
			_, err := d.Create(context.Background(), &drivertest.TestModel{Name: fmt.Sprintf("new%d", i)})
			if err != nil {
				errc <- err
			}
		}()
	}

	// Concurrent reads
	for i := 0; i < ops; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := d.FindByID(context.Background(), fmt.Sprint(seeds[0].ID))
			if err != nil {
				errc <- err
			}
		}()
	}

	// Concurrent updates
	for i := 0; i < ops; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			item := *seeds[2]
			item.Name = "updated"
			_, err := d.Update(context.Background(), &item)
			if err != nil {
				errc <- err
			}
		}()
	}

	wg.Wait()
	close(errc)

	for err := range errc {
		t.Errorf("mixed operation error: %v", err)
	}
}
