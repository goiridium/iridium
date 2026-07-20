package drivertest

import (
	"fmt"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/network/request"
)

// DriverFactory creates a fresh, empty IDriver[TestModel] for each test.
// The factory is called once per sub-test so each test receives an
// isolated store.
type DriverFactory func(t *testing.T) driver.IDriver[TestModel]

// RunBehaviouralSuite executes the shared CRUD and ListQuery behavioural
// tests against any IDriver[TestModel]. It is the caller's responsibility
// to supply a factory that returns a fully initialised, empty driver.
func RunBehaviouralSuite(t *testing.T, factory DriverFactory) {
	t.Helper()
	t.Run("CRUD", func(t *testing.T) {
		runCRUD(t, factory)
	})
	t.Run("ListQuery", func(t *testing.T) {
		runListQuery(t, factory)
	})
	t.Run("CursorQuery", func(t *testing.T) {
		runCursorQuery(t, factory)
	})
	t.Run("EdgeCases", func(t *testing.T) {
		runEdgeCases(t, factory)
	})
	t.Run("StateCallback", func(t *testing.T) {
		runStateCallback(t, factory)
	})
}

func runCursorQuery(t *testing.T, factory DriverFactory) {
	t.Run("continues_from_sort_tuple_after_boundary_changes", func(t *testing.T) {
		t.Parallel()
		d := factory(t)
		cursorDriver, ok := d.(driver.ICursorDriver[TestModel])
		if !ok {
			t.Skip("driver does not implement cursor pagination")
		}
		created, err := d.Create(
			&TestModel{Name: "one", Score: 10},
			&TestModel{Name: "two", Score: 10},
			&TestModel{Name: "three", Score: 20},
			&TestModel{Name: "four", Score: 30},
			&TestModel{Name: "five", Score: 40},
		)
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		columns := Cols[TestModel](SortableCol[TestModel]("Score"))
		state := request.TableRequest{
			Page: 1, PerPage: 2,
			Sort: []request.TableSort{{Column: "Score", Direction: enum.SORTASCENDING}},
		}

		first, err := cursorDriver.ListCursorQuery(columns, nil, NewCtx(state))
		if err != nil {
			t.Fatalf("first cursor page: %v", err)
		}
		if len(first.Rows) != 2 || first.Rows[0].ID != fmt.Sprint(created[0].ID) || first.Rows[1].ID != fmt.Sprint(created[1].ID) {
			t.Fatalf("unexpected first cursor page: %#v", first.Rows)
		}
		if !first.HasNextPage || first.Rows[1].Cursor == "" {
			t.Fatal("first cursor page should expose a forward boundary")
		}

		if err := d.Delete(created[1]); err != nil {
			t.Fatalf("delete boundary row: %v", err)
		}
		if _, err := d.Create(&TestModel{Name: "inserted ahead", Score: 0}); err != nil {
			t.Fatalf("insert row ahead of boundary: %v", err)
		}
		state.Page = 2
		state.Cursor = first.Rows[1].Cursor
		second, err := cursorDriver.ListCursorQuery(columns, nil, NewCtx(state))
		if err != nil {
			t.Fatalf("second cursor page: %v", err)
		}
		if len(second.Rows) != 2 || second.Rows[0].ID != fmt.Sprint(created[2].ID) || second.Rows[1].ID != fmt.Sprint(created[3].ID) {
			t.Fatalf("cursor drifted after insert/delete ahead of boundary: %#v", second.Rows)
		}

		state.Page = 1
		state.Cursor = second.Rows[0].Cursor
		state.CursorDirection = "previous"
		previous, err := cursorDriver.ListCursorQuery(columns, nil, NewCtx(state))
		if err != nil {
			t.Fatalf("previous cursor page: %v", err)
		}
		if len(previous.Rows) != 2 || previous.Rows[0].Model.Name != "inserted ahead" || previous.Rows[1].ID != fmt.Sprint(created[0].ID) {
			t.Fatalf("unexpected previous cursor page: %#v", previous.Rows)
		}
	})

	t.Run("rejects_cursor_after_sort_changes", func(t *testing.T) {
		t.Parallel()
		d := factory(t)
		cursorDriver, ok := d.(driver.ICursorDriver[TestModel])
		if !ok {
			t.Skip("driver does not implement cursor pagination")
		}
		if _, err := d.Create(&TestModel{Name: "one", Score: 1}, &TestModel{Name: "two", Score: 2}); err != nil {
			t.Fatalf("Create: %v", err)
		}
		columns := Cols[TestModel](SortableCol[TestModel]("Score"))
		ascending := request.TableRequest{Page: 1, PerPage: 1, Sort: []request.TableSort{{Column: "Score", Direction: enum.SORTASCENDING}}}
		first, err := cursorDriver.ListCursorQuery(columns, nil, NewCtx(ascending))
		if err != nil {
			t.Fatalf("first cursor page: %v", err)
		}
		descending := ascending
		descending.Cursor = first.Rows[0].Cursor
		descending.Sort = []request.TableSort{{Column: "Score", Direction: enum.SORTDESCENDING}}
		if _, err := cursorDriver.ListCursorQuery(columns, nil, NewCtx(descending)); err == nil {
			t.Fatal("expected cursor scope mismatch after sort changed")
		}
	})

	t.Run("rejects_unreconstructable_custom_sort", func(t *testing.T) {
		t.Parallel()
		d := factory(t)
		cursorDriver, ok := d.(driver.ICursorDriver[TestModel])
		if !ok {
			t.Skip("driver does not implement cursor pagination")
		}
		if _, err := d.Create(&TestModel{Name: "one", Score: 1}); err != nil {
			t.Fatalf("Create: %v", err)
		}
		columns := Cols[TestModel](&TestColumn[TestModel]{Key: "Score", Sortable: true, CustomSortQuery: true})
		state := request.TableRequest{Page: 1, PerPage: 1, Sort: []request.TableSort{{Column: "Score", Direction: enum.SORTASCENDING}}}
		if _, err := cursorDriver.ListCursorQuery(columns, nil, NewCtx(state)); err == nil {
			t.Fatal("expected custom sort without a cursor predicate to be rejected")
		}
	})
}

// -----------------------------------------------------------------------
// CRUD sub-suite
// -----------------------------------------------------------------------

func runCRUD(t *testing.T, factory DriverFactory) {
	t.Run("Create/single", func(t *testing.T) {
		t.Parallel()
		d := factory(t)
		result, err := d.Create(&TestModel{Name: "Alice", Status: "open", Score: 10})
		if err != nil {
			t.Fatalf("Create returned unexpected error: %v", err)
		}
		if len(result) != 1 {
			t.Fatalf("expected 1 result, got %d", len(result))
		}
		if result[0].Name != "Alice" {
			t.Errorf("Name: expected %q, got %q", "Alice", result[0].Name)
		}
		if result[0].ID == 0 {
			t.Error("expected non-zero ID after Create")
		}
	})

	t.Run("Create/bulk_variadic", func(t *testing.T) {
		t.Parallel()
		d := factory(t)
		results, err := d.Create(
			&TestModel{Name: "A", Status: "open", Score: 1},
			&TestModel{Name: "B", Status: "closed", Score: 2},
			&TestModel{Name: "C", Status: "open", Score: 3},
		)
		if err != nil {
			t.Fatalf("Create (bulk) returned unexpected error: %v", err)
		}
		if len(results) != 3 {
			t.Fatalf("expected 3 results, got %d", len(results))
		}
		for i, r := range results {
			if r.ID == 0 {
				t.Errorf("results[%d]: expected non-zero ID", i)
			}
		}
	})

	t.Run("Create/ids_are_unique", func(t *testing.T) {
		t.Parallel()
		d := factory(t)
		r, err := d.Create(
			&TestModel{Name: "X"},
			&TestModel{Name: "Y"},
		)
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		if r[0].ID == r[1].ID {
			t.Errorf("expected distinct IDs, both got %d", r[0].ID)
		}
	})

	t.Run("FindByID/existing", func(t *testing.T) {
		t.Parallel()
		d := factory(t)
		created, err := d.Create(&TestModel{Name: "Bob", Status: "open", Score: 5})
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		id := fmt.Sprint(created[0].ID)
		found, err := d.FindByID(id)
		if err != nil {
			t.Fatalf("FindByID(%q) returned unexpected error: %v", id, err)
		}
		if found.Name != "Bob" {
			t.Errorf("Name: expected %q, got %q", "Bob", found.Name)
		}
		if found.ID != created[0].ID {
			t.Errorf("ID: expected %d, got %d", created[0].ID, found.ID)
		}
	})

	t.Run("FindByID/not_found", func(t *testing.T) {
		t.Parallel()
		d := factory(t)
		_, err := d.FindByID("999999")
		if err == nil {
			t.Error("expected error for missing ID, got nil")
		}
	})

	t.Run("FindByID/empty_store", func(t *testing.T) {
		t.Parallel()
		d := factory(t)
		_, err := d.FindByID("1")
		if err == nil {
			t.Error("expected error on empty store, got nil")
		}
	})

	t.Run("Update/single", func(t *testing.T) {
		t.Parallel()
		d := factory(t)
		created, err := d.Create(&TestModel{Name: "Carol", Status: "open", Score: 7})
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		item := created[0]
		item.Name = "Carol Updated"
		item.Score = 99
		updated, err := d.Update(item)
		if err != nil {
			t.Fatalf("Update returned unexpected error: %v", err)
		}
		if updated[0].Name != "Carol Updated" {
			t.Errorf("Name: expected %q, got %q", "Carol Updated", updated[0].Name)
		}
		if updated[0].Score != 99 {
			t.Errorf("Score: expected 99, got %d", updated[0].Score)
		}
	})

	t.Run("Update/bulk_variadic", func(t *testing.T) {
		t.Parallel()
		d := factory(t)
		results, err := d.Create(
			&TestModel{Name: "P", Score: 1},
			&TestModel{Name: "Q", Score: 2},
		)
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		results[0].Name = "P Updated"
		results[1].Name = "Q Updated"
		updated, err := d.Update(results[0], results[1])
		if err != nil {
			t.Fatalf("Update (bulk): %v", err)
		}
		if updated[0].Name != "P Updated" || updated[1].Name != "Q Updated" {
			t.Error("bulk Update did not apply all changes")
		}
	})

	t.Run("Update/not_found_returns_error", func(t *testing.T) {
		t.Parallel()
		d := factory(t)
		ghost := &TestModel{ID: 888888, Name: "Ghost"}
		_, err := d.Update(ghost)
		if err == nil {
			t.Error("expected error when updating non-existent record, got nil")
		}
	})

	t.Run("Update/persisted_across_find", func(t *testing.T) {
		t.Parallel()
		d := factory(t)
		created, err := d.Create(&TestModel{Name: "Dan"})
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		item := created[0]
		item.Name = "Dan v2"
		if _, err := d.Update(item); err != nil {
			t.Fatalf("Update: %v", err)
		}
		found, err := d.FindByID(fmt.Sprint(item.ID))
		if err != nil {
			t.Fatalf("FindByID after Update: %v", err)
		}
		if found.Name != "Dan v2" {
			t.Errorf("post-Update FindByID: expected %q, got %q", "Dan v2", found.Name)
		}
	})

	t.Run("Upsert/inserts_new_record", func(t *testing.T) {
		t.Parallel()
		d := factory(t)
		m := &TestModel{Name: "Dave", Status: "open", Score: 3}
		results, err := d.Upsert(m)
		if err != nil {
			t.Fatalf("Upsert (insert): %v", err)
		}
		if results[0].ID == 0 {
			t.Error("expected non-zero ID after Upsert insert")
		}
		found, err := d.FindByID(fmt.Sprint(results[0].ID))
		if err != nil {
			t.Fatalf("FindByID after Upsert insert: %v", err)
		}
		if found.Name != "Dave" {
			t.Errorf("Name: expected %q, got %q", "Dave", found.Name)
		}
	})

	t.Run("Upsert/updates_existing_record", func(t *testing.T) {
		t.Parallel()
		d := factory(t)
		created, err := d.Create(&TestModel{Name: "Eve", Score: 4})
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		item := created[0]
		item.Name = "Eve Updated"
		if _, err = d.Upsert(item); err != nil {
			t.Fatalf("Upsert (update): %v", err)
		}
		found, err := d.FindByID(fmt.Sprint(item.ID))
		if err != nil {
			t.Fatalf("FindByID after Upsert update: %v", err)
		}
		if found.Name != "Eve Updated" {
			t.Errorf("expected %q, got %q", "Eve Updated", found.Name)
		}
	})

	t.Run("Upsert/idempotent_on_duplicate", func(t *testing.T) {
		t.Parallel()
		d := factory(t)
		first, err := d.Upsert(&TestModel{Name: "Frank", Score: 5})
		if err != nil {
			t.Fatalf("first Upsert: %v", err)
		}
		// Upsert the same ID with updated values - must update, not duplicate.
		second, err := d.Upsert(&TestModel{ID: first[0].ID, Name: "Frank v2", Score: 50})
		if err != nil {
			t.Fatalf("second Upsert: %v", err)
		}
		if second[0].Name != "Frank v2" {
			t.Errorf("expected %q, got %q", "Frank v2", second[0].Name)
		}
		// Verify only one record exists.
		res, err := d.ListQuery(
			Cols[TestModel](Col[TestModel]("Name")),
			nil,
			DefaultCtx(),
		)
		if err != nil {
			t.Fatalf("ListQuery after duplicate Upsert: %v", err)
		}
		if res.Count != 1 {
			t.Errorf("expected 1 record after idempotent Upsert, got %d", res.Count)
		}
	})

	t.Run("Delete/single", func(t *testing.T) {
		t.Parallel()
		d := factory(t)
		created, err := d.Create(&TestModel{Name: "Grace", Score: 6})
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		if err := d.Delete(created[0]); err != nil {
			t.Fatalf("Delete returned unexpected error: %v", err)
		}
		_, err = d.FindByID(fmt.Sprint(created[0].ID))
		if err == nil {
			t.Error("expected error after Delete - record still retrievable")
		}
	})

	t.Run("Delete/bulk", func(t *testing.T) {
		t.Parallel()
		d := factory(t)
		created, err := d.Create(
			&TestModel{Name: "H1", Score: 1},
			&TestModel{Name: "H2", Score: 2},
			&TestModel{Name: "H3", Score: 3},
		)
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		if err := d.Delete(created...); err != nil {
			t.Fatalf("Delete (bulk) returned unexpected error: %v", err)
		}
		res, err := d.ListQuery(
			Cols[TestModel](Col[TestModel]("Name")),
			nil,
			DefaultCtx(),
		)
		if err != nil {
			t.Fatalf("ListQuery after bulk Delete: %v", err)
		}
		if res.Count != 0 {
			t.Errorf("expected 0 records after bulk Delete, got %d", res.Count)
		}
	})

	t.Run("Delete/does_not_affect_other_records", func(t *testing.T) {
		t.Parallel()
		d := factory(t)
		created, err := d.Create(
			&TestModel{Name: "Keep"},
			&TestModel{Name: "Remove"},
		)
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		if err := d.Delete(created[1]); err != nil {
			t.Fatalf("Delete: %v", err)
		}
		found, err := d.FindByID(fmt.Sprint(created[0].ID))
		if err != nil {
			t.Fatalf("FindByID after partial Delete: %v", err)
		}
		if found.Name != "Keep" {
			t.Errorf("unrelated record mutated: expected %q, got %q", "Keep", found.Name)
		}
	})
}

// -----------------------------------------------------------------------
// ListQuery sub-suite
// -----------------------------------------------------------------------

// seedData inserts five records with predictable names and statuses.
// Names chosen so that sorting them lexicographically gives a clear
// ordering: Alpha < Beta < Delta < Epsilon < Gamma.
// Statuses use "open"/"closed" so that "open" is not a substring of
// "closed", avoiding accidental substring matches in search tests.
func seedData(t *testing.T, d driver.IDriver[TestModel]) {
	t.Helper()
	_, err := d.Create(
		&TestModel{Name: "Alpha", Status: "open", Score: 30},
		&TestModel{Name: "Beta", Status: "closed", Score: 10},
		&TestModel{Name: "Gamma", Status: "open", Score: 20},
		&TestModel{Name: "Delta", Status: "closed", Score: 40},
		&TestModel{Name: "Epsilon", Status: "open", Score: 5},
	)
	if err != nil {
		t.Fatalf("seed Create: %v", err)
	}
}

func runListQuery(t *testing.T, factory DriverFactory) {
	t.Run("empty_store_returns_zero_count", func(t *testing.T) {
		t.Parallel()
		d := factory(t)
		res, err := d.ListQuery(
			Cols[TestModel](Col[TestModel]("Name")),
			nil,
			DefaultCtx(),
		)
		if err != nil {
			t.Fatalf("ListQuery on empty store: %v", err)
		}
		if res.Count != 0 {
			t.Errorf("expected count 0 on empty store, got %d", res.Count)
		}
		if len(res.Rows) != 0 {
			t.Errorf("expected 0 rows on empty store, got %d", len(res.Rows))
		}
	})

	t.Run("result_structure/row_ids_populated", func(t *testing.T) {
		t.Parallel()
		d := factory(t)
		created, err := d.Create(&TestModel{Name: "Ida", Status: "open", Score: 11})
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		res, err := d.ListQuery(
			Cols[TestModel](Col[TestModel]("Name"), Col[TestModel]("Status")),
			nil,
			DefaultCtx(),
		)
		if err != nil {
			t.Fatalf("ListQuery: %v", err)
		}
		if res.Count != 1 {
			t.Fatalf("expected 1 row, got %d", res.Count)
		}
		row := res.Rows[0]
		if row.ID == "" {
			t.Error("expected non-empty row ID")
		}
		if row.ID != fmt.Sprint(created[0].ID) {
			t.Errorf("row ID %q != created ID %d", row.ID, created[0].ID)
		}
		if row.Model.Name != "Ida" {
			t.Errorf("row Model.Name: expected %q, got %q", "Ida", row.Model.Name)
		}
	})

	// --- Pagination ---

	t.Run("pagination/page1_limited", func(t *testing.T) {
		t.Parallel()
		d := factory(t)
		seedData(t, d)
		res, err := d.ListQuery(
			Cols[TestModel](Col[TestModel]("Name")),
			nil,
			NewCtx(request.TableRequest{Page: 1, PerPage: 2}),
		)
		if err != nil {
			t.Fatalf("ListQuery: %v", err)
		}
		if res.Count != 5 {
			t.Errorf("total count: expected 5, got %d", res.Count)
		}
		if len(res.Rows) != 2 {
			t.Errorf("rows on page 1: expected 2, got %d", len(res.Rows))
		}
	})

	t.Run("pagination/page2", func(t *testing.T) {
		t.Parallel()
		d := factory(t)
		seedData(t, d)
		res, err := d.ListQuery(
			Cols[TestModel](Col[TestModel]("Name")),
			nil,
			NewCtx(request.TableRequest{Page: 2, PerPage: 2}),
		)
		if err != nil {
			t.Fatalf("ListQuery: %v", err)
		}
		if len(res.Rows) != 2 {
			t.Errorf("rows on page 2: expected 2, got %d", len(res.Rows))
		}
	})

	t.Run("pagination/bounded_window", func(t *testing.T) {
		t.Parallel()
		d := factory(t)
		seedData(t, d)
		ctx := NewCtx(request.TableRequest{Page: 1, PerPage: 2})
		ctx.PaginationWindow = &ctxDriver.PaginationWindow{Offset: 1, Limit: 3}
		res, err := d.ListQuery(
			Cols[TestModel](Col[TestModel]("Name")),
			nil,
			ctx,
		)
		if err != nil {
			t.Fatalf("ListQuery: %v", err)
		}
		if len(res.Rows) != 3 {
			t.Fatalf("rows in bounded window: expected 3, got %d", len(res.Rows))
		}
		if res.Rows[0].Model.Name != "Beta" || res.Rows[2].Model.Name != "Delta" {
			t.Errorf("expected retained rows Beta through Delta, got %q through %q", res.Rows[0].Model.Name, res.Rows[2].Model.Name)
		}
	})

	t.Run("sorting/equal_values_use_id_tie_breaker", func(t *testing.T) {
		t.Parallel()
		d := factory(t)
		created, err := d.Create(
			&TestModel{Name: "third", Score: 10},
			&TestModel{Name: "first", Score: 10},
			&TestModel{Name: "second", Score: 10},
		)
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		res, err := d.ListQuery(
			Cols[TestModel](Col[TestModel]("Score")),
			nil,
			NewCtx(request.TableRequest{
				Page: 1, PerPage: 10,
				Sort: []request.TableSort{{Column: "Score", Direction: enum.SORTDESCENDING}},
			}),
		)
		if err != nil {
			t.Fatalf("ListQuery: %v", err)
		}
		if len(res.Rows) != 3 {
			t.Fatalf("expected three rows, got %d", len(res.Rows))
		}
		for index, row := range res.Rows {
			expected := created[len(created)-1-index].ID
			if row.ID != fmt.Sprint(expected) {
				t.Fatalf("row %d: expected ID %d, got %s", index, expected, row.ID)
			}
		}
	})

	t.Run("pagination/last_page_partial", func(t *testing.T) {
		t.Parallel()
		d := factory(t)
		seedData(t, d)
		// 5 items, 2 per page → page 3 has 1 item.
		res, err := d.ListQuery(
			Cols[TestModel](Col[TestModel]("Name")),
			nil,
			NewCtx(request.TableRequest{Page: 3, PerPage: 2}),
		)
		if err != nil {
			t.Fatalf("ListQuery: %v", err)
		}
		if len(res.Rows) != 1 {
			t.Errorf("rows on last partial page: expected 1, got %d", len(res.Rows))
		}
	})

	t.Run("pagination/beyond_last_page_empty", func(t *testing.T) {
		t.Parallel()
		d := factory(t)
		seedData(t, d)
		res, err := d.ListQuery(
			Cols[TestModel](Col[TestModel]("Name")),
			nil,
			NewCtx(request.TableRequest{Page: 99, PerPage: 10}),
		)
		if err != nil {
			t.Fatalf("ListQuery: %v", err)
		}
		if len(res.Rows) != 0 {
			t.Errorf("expected 0 rows beyond last page, got %d", len(res.Rows))
		}
	})

	// --- Search ---

	t.Run("search/exact_match", func(t *testing.T) {
		t.Parallel()
		d := factory(t)
		seedData(t, d)
		res, err := d.ListQuery(
			Cols[TestModel](SearchableCol[TestModel]("Name")),
			nil,
			NewCtx(request.TableRequest{Page: 1, PerPage: 10, Search: "Alpha"}),
		)
		if err != nil {
			t.Fatalf("ListQuery (search exact): %v", err)
		}
		if res.Count != 1 {
			t.Errorf("expected count 1 for exact search, got %d", res.Count)
		}
		if len(res.Rows) == 0 || res.Rows[0].Model.Name != "Alpha" {
			t.Errorf("expected row with Name %q", "Alpha")
		}
	})

	t.Run("search/partial_match", func(t *testing.T) {
		t.Parallel()
		d := factory(t)
		seedData(t, d)
		// "lpha" is only present in "Alpha".
		res, err := d.ListQuery(
			Cols[TestModel](SearchableCol[TestModel]("Name")),
			nil,
			NewCtx(request.TableRequest{Page: 1, PerPage: 10, Search: "lpha"}),
		)
		if err != nil {
			t.Fatalf("ListQuery (search partial): %v", err)
		}
		if res.Count != 1 {
			t.Errorf("expected count 1 for partial search, got %d", res.Count)
		}
	})

	t.Run("search/case_insensitive", func(t *testing.T) {
		t.Parallel()
		d := factory(t)
		seedData(t, d)
		res, err := d.ListQuery(
			Cols[TestModel](SearchableCol[TestModel]("Name")),
			nil,
			NewCtx(request.TableRequest{Page: 1, PerPage: 10, Search: "alpha"}),
		)
		if err != nil {
			t.Fatalf("ListQuery (search case-insensitive): %v", err)
		}
		if res.Count != 1 {
			t.Errorf("expected count 1 for lowercase search, got %d", res.Count)
		}
	})

	t.Run("search/no_match_returns_zero", func(t *testing.T) {
		t.Parallel()
		d := factory(t)
		seedData(t, d)
		res, err := d.ListQuery(
			Cols[TestModel](SearchableCol[TestModel]("Name")),
			nil,
			NewCtx(request.TableRequest{Page: 1, PerPage: 10, Search: "ZZZNOMATCH"}),
		)
		if err != nil {
			t.Fatalf("ListQuery (no-match search): %v", err)
		}
		if res.Count != 0 {
			t.Errorf("expected 0 rows for no-match search, got %d", res.Count)
		}
	})

	t.Run("search/empty_returns_all", func(t *testing.T) {
		t.Parallel()
		d := factory(t)
		seedData(t, d)
		res, err := d.ListQuery(
			Cols[TestModel](SearchableCol[TestModel]("Name")),
			nil,
			NewCtx(request.TableRequest{Page: 1, PerPage: 10, Search: ""}),
		)
		if err != nil {
			t.Fatalf("ListQuery (empty search): %v", err)
		}
		if res.Count != 5 {
			t.Errorf("expected 5 rows for empty search, got %d", res.Count)
		}
	})

	t.Run("search/multi_column_any_match", func(t *testing.T) {
		t.Parallel()
		d := factory(t)
		seedData(t, d)
		// "open" only appears in Status (3 records: Alpha, Gamma, Epsilon).
		// No Name contains "open", so result is 3.
		res, err := d.ListQuery(
			Cols[TestModel](
				SearchableCol[TestModel]("Name"),
				SearchableCol[TestModel]("Status"),
			),
			nil,
			NewCtx(request.TableRequest{Page: 1, PerPage: 10, Search: "open"}),
		)
		if err != nil {
			t.Fatalf("ListQuery (multi-col search): %v", err)
		}
		if res.Count != 3 {
			t.Errorf("expected 3 rows matching 'open' across Name+Status, got %d", res.Count)
		}
	})

	// --- Sort ---

	t.Run("sort/ascending", func(t *testing.T) {
		t.Parallel()
		d := factory(t)
		seedData(t, d)
		res, err := d.ListQuery(
			Cols[TestModel](SortableCol[TestModel]("Name")),
			nil,
			NewCtx(request.TableRequest{
				Page:    1,
				PerPage: 10,
				Sort: []request.TableSort{
					{Column: "Name", Direction: enum.SORTASCENDING},
				},
			}),
		)
		if err != nil {
			t.Fatalf("ListQuery (sort asc): %v", err)
		}
		if res.Count != 5 {
			t.Fatalf("expected 5 rows, got %d", res.Count)
		}
		// Lexicographic ascending: Alpha, Beta, Delta, Epsilon, Gamma.
		want := []string{"Alpha", "Beta", "Delta", "Epsilon", "Gamma"}
		for i, name := range want {
			if res.Rows[i].Model.Name != name {
				t.Errorf("sort asc row[%d]: expected %q, got %q", i, name, res.Rows[i].Model.Name)
			}
		}
	})

	t.Run("sort/descending", func(t *testing.T) {
		t.Parallel()
		d := factory(t)
		seedData(t, d)
		res, err := d.ListQuery(
			Cols[TestModel](SortableCol[TestModel]("Name")),
			nil,
			NewCtx(request.TableRequest{
				Page:    1,
				PerPage: 10,
				Sort: []request.TableSort{
					{Column: "Name", Direction: enum.SORTDESCENDING},
				},
			}),
		)
		if err != nil {
			t.Fatalf("ListQuery (sort desc): %v", err)
		}
		if res.Count != 5 {
			t.Fatalf("expected 5 rows, got %d", res.Count)
		}
		// Lexicographic descending: Gamma, Epsilon, Delta, Beta, Alpha.
		want := []string{"Gamma", "Epsilon", "Delta", "Beta", "Alpha"}
		for i, name := range want {
			if res.Rows[i].Model.Name != name {
				t.Errorf("sort desc row[%d]: expected %q, got %q", i, name, res.Rows[i].Model.Name)
			}
		}
	})

	t.Run("sort/none_does_not_error", func(t *testing.T) {
		t.Parallel()
		d := factory(t)
		seedData(t, d)
		res, err := d.ListQuery(
			Cols[TestModel](SortableCol[TestModel]("Name")),
			nil,
			NewCtx(request.TableRequest{
				Page:    1,
				PerPage: 10,
				Sort: []request.TableSort{
					{Column: "Name", Direction: enum.SORTNONE},
				},
			}),
		)
		if err != nil {
			t.Fatalf("ListQuery (sort none): %v", err)
		}
		if res.Count != 5 {
			t.Errorf("expected 5 rows with sort none, got %d", res.Count)
		}
	})

	// --- Search + Sort combined ---

	t.Run("search_and_sort_combined", func(t *testing.T) {
		t.Parallel()
		d := factory(t)
		seedData(t, d)
		// Search for "open" (3 hits), then sort by Name ascending.
		col := &TestColumn[TestModel]{Key: "Name", Searchable: true, Sortable: true}
		statusCol := &TestColumn[TestModel]{Key: "Status", Searchable: true}
		res, err := d.ListQuery(
			[]driver.IDriverColumn[TestModel]{col, statusCol},
			nil,
			NewCtx(request.TableRequest{
				Page:    1,
				PerPage: 10,
				Search:  "open",
				Sort:    []request.TableSort{{Column: "Name", Direction: enum.SORTASCENDING}},
			}),
		)
		if err != nil {
			t.Fatalf("ListQuery (search+sort): %v", err)
		}
		if res.Count != 3 {
			t.Fatalf("expected 3 open rows, got %d", res.Count)
		}
		// Sorted: Alpha, Epsilon, Gamma.
		want := []string{"Alpha", "Epsilon", "Gamma"}
		for i, name := range want {
			if res.Rows[i].Model.Name != name {
				t.Errorf("search+sort row[%d]: expected %q, got %q", i, name, res.Rows[i].Model.Name)
			}
		}
	})

	// --- Search + Pagination combined ---

	t.Run("search_and_pagination_combined", func(t *testing.T) {
		t.Parallel()
		d := factory(t)
		seedData(t, d)
		// Search for "open" (3 hits), page 2 with 2 per page → 1 row.
		res, err := d.ListQuery(
			Cols[TestModel](SearchableCol[TestModel]("Status")),
			nil,
			NewCtx(request.TableRequest{
				Page:    2,
				PerPage: 2,
				Search:  "open",
			}),
		)
		if err != nil {
			t.Fatalf("ListQuery (search+page): %v", err)
		}
		if res.Count != 3 {
			t.Errorf("total count should be 3 (all open), got %d", res.Count)
		}
		if len(res.Rows) != 1 {
			t.Errorf("page 2 rows: expected 1, got %d", len(res.Rows))
		}
	})

	// --- Multiple columns returned ---

	t.Run("result_structure/multi_column_data", func(t *testing.T) {
		t.Parallel()
		d := factory(t)
		_, err := d.Create(&TestModel{Name: "Zara", Status: "active", Score: 42})
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		res, err := d.ListQuery(
			Cols[TestModel](Col[TestModel]("Name"), Col[TestModel]("Status")),
			nil,
			DefaultCtx(),
		)
		if err != nil {
			t.Fatalf("ListQuery: %v", err)
		}
		if len(res.Rows) != 1 {
			t.Fatalf("expected 1 row, got %d", len(res.Rows))
		}
		row := res.Rows[0]
		if len(row.Data) != 2 {
			t.Fatalf("expected 2 data columns, got %d", len(row.Data))
		}
		if row.Data[0] != "Zara" {
			t.Errorf("Data[0]: expected %q, got %q", "Zara", row.Data[0])
		}
		if row.Data[1] != "active" {
			t.Errorf("Data[1]: expected %q, got %q", "active", row.Data[1])
		}
	})
}

// -----------------------------------------------------------------------
// Edge cases sub-suite
// -----------------------------------------------------------------------

func runEdgeCases(t *testing.T, factory DriverFactory) {
	t.Run("Create/preserves_all_fields", func(t *testing.T) {
		t.Parallel()
		d := factory(t)
		m := &TestModel{Name: "Full", Status: "active", Score: 77}
		created, err := d.Create(m)
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		found, err := d.FindByID(fmt.Sprint(created[0].ID))
		if err != nil {
			t.Fatalf("FindByID: %v", err)
		}
		if found.Name != "Full" || found.Status != "active" || found.Score != 77 {
			t.Errorf("fields not preserved: got Name=%q Status=%q Score=%d",
				found.Name, found.Status, found.Score)
		}
	})

	t.Run("Update/does_not_affect_other_records", func(t *testing.T) {
		t.Parallel()
		d := factory(t)
		created, err := d.Create(
			&TestModel{Name: "Untouched", Score: 1},
			&TestModel{Name: "Target", Score: 2},
		)
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		created[1].Name = "Changed"
		if _, err := d.Update(created[1]); err != nil {
			t.Fatalf("Update: %v", err)
		}
		other, err := d.FindByID(fmt.Sprint(created[0].ID))
		if err != nil {
			t.Fatalf("FindByID other: %v", err)
		}
		if other.Name != "Untouched" {
			t.Errorf("Update leaked to other record: Name=%q", other.Name)
		}
	})

	t.Run("Upsert/bulk_variadic", func(t *testing.T) {
		t.Parallel()
		d := factory(t)
		// Insert two fresh records via Upsert.
		results, err := d.Upsert(
			&TestModel{Name: "U1", Score: 1},
			&TestModel{Name: "U2", Score: 2},
		)
		if err != nil {
			t.Fatalf("Upsert (bulk insert): %v", err)
		}
		if len(results) != 2 {
			t.Fatalf("expected 2 results, got %d", len(results))
		}
		for i, r := range results {
			if r.ID == 0 {
				t.Errorf("results[%d]: expected non-zero ID", i)
			}
		}
	})

	t.Run("Delete/deleting_already_deleted_does_not_error", func(t *testing.T) {
		t.Parallel()
		d := factory(t)
		created, err := d.Create(&TestModel{Name: "Ephemeral"})
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		if err := d.Delete(created[0]); err != nil {
			t.Fatalf("first Delete: %v", err)
		}
		// Second delete of the same record - should not panic.
		// Some drivers may error, some may not; we just check for no panics.
		_ = d.Delete(created[0])
	})

	t.Run("ListQuery/single_column_returns_correct_data", func(t *testing.T) {
		t.Parallel()
		d := factory(t)
		_, err := d.Create(&TestModel{Name: "Single", Status: "ok", Score: 9})
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		res, err := d.ListQuery(
			Cols[TestModel](Col[TestModel]("Name")),
			nil,
			DefaultCtx(),
		)
		if err != nil {
			t.Fatalf("ListQuery: %v", err)
		}
		if len(res.Rows) != 1 {
			t.Fatalf("expected 1 row, got %d", len(res.Rows))
		}
		if len(res.Rows[0].Data) != 1 {
			t.Fatalf("expected 1 data column, got %d", len(res.Rows[0].Data))
		}
		if res.Rows[0].Data[0] != "Single" {
			t.Errorf("Data[0]: expected %q, got %q", "Single", res.Rows[0].Data[0])
		}
	})

	t.Run("CRUD/create_then_delete_then_create_reuses_nothing", func(t *testing.T) {
		t.Parallel()
		d := factory(t)
		first, err := d.Create(&TestModel{Name: "first"})
		if err != nil {
			t.Fatalf("first Create: %v", err)
		}
		firstID := first[0].ID
		if err := d.Delete(first[0]); err != nil {
			t.Fatalf("Delete: %v", err)
		}
		second, err := d.Create(&TestModel{Name: "second"})
		if err != nil {
			t.Fatalf("second Create: %v", err)
		}
		// The new record must have a different ID (no ID reuse).
		if second[0].ID == firstID {
			t.Errorf("new record reused deleted ID %d", firstID)
		}
	})

	t.Run("FindByID/returns_fresh_copy", func(t *testing.T) {
		t.Parallel()
		d := factory(t)
		created, err := d.Create(&TestModel{Name: "Original"})
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		id := fmt.Sprint(created[0].ID)

		found1, err := d.FindByID(id)
		if err != nil {
			t.Fatalf("first FindByID: %v", err)
		}
		found2, err := d.FindByID(id)
		if err != nil {
			t.Fatalf("second FindByID: %v", err)
		}
		// Mutating found1 must not affect found2.
		found1.Name = "Mutated"
		if found2.Name != "Original" {
			t.Errorf("mutation leaked between FindByID calls")
		}
	})
}

// -----------------------------------------------------------------------
// StateCallback sub-suite
// -----------------------------------------------------------------------

func runStateCallback(t *testing.T, factory DriverFactory) {
	// ---- state transform is applied ----------------------------------------

	t.Run("callback_transforms_cell_value", func(t *testing.T) {
		t.Parallel()
		d := factory(t)
		_, err := d.Create(&TestModel{Name: "Alice", Status: "open", Score: 10})
		if err != nil {
			t.Fatalf("Create: %v", err)
		}

		col := ColWithState[TestModel]("Name", func(val string, _ *ctxDriver.TableCell[TestModel]) string {
			return strings.ToUpper(val)
		})

		res, err := d.ListQuery(
			[]driver.IDriverColumn[TestModel]{col},
			nil,
			DefaultCtx(),
		)
		if err != nil {
			t.Fatalf("ListQuery: %v", err)
		}
		if len(res.Rows) != 1 {
			t.Fatalf("expected 1 row, got %d", len(res.Rows))
		}
		if res.Rows[0].Data[0] != "ALICE" {
			t.Errorf("state callback: expected %q, got %q", "ALICE", res.Rows[0].Data[0])
		}
	})

	// ---- ctx carries the correct model and raw value -----------------------

	t.Run("callback_receives_model_and_raw_value", func(t *testing.T) {
		t.Parallel()
		d := factory(t)
		_, err := d.Create(&TestModel{Name: "Bob", Status: "open", Score: 42})
		if err != nil {
			t.Fatalf("Create: %v", err)
		}

		var capturedModel *TestModel
		var capturedRaw string

		col := ColWithState[TestModel]("Name", func(val string, ctx *ctxDriver.TableCell[TestModel]) string {
			capturedModel = ctx.Model
			capturedRaw = val
			return val + "-seen"
		})

		res, err := d.ListQuery(
			[]driver.IDriverColumn[TestModel]{col},
			nil,
			DefaultCtx(),
		)
		if err != nil {
			t.Fatalf("ListQuery: %v", err)
		}
		if len(res.Rows) != 1 {
			t.Fatalf("expected 1 row, got %d", len(res.Rows))
		}
		if capturedRaw != "Bob" {
			t.Errorf("ctx.Value: expected %q, got %q", "Bob", capturedRaw)
		}
		if capturedModel == nil {
			t.Fatal("ctx.Model was nil")
		}
		if capturedModel.Name != "Bob" {
			t.Errorf("ctx.Model.Name: expected %q, got %q", "Bob", capturedModel.Name)
		}
		if res.Rows[0].Data[0] != "Bob-seen" {
			t.Errorf("transformed value: expected %q, got %q", "Bob-seen", res.Rows[0].Data[0])
		}
	})

	// ---- callback on a non-struct-field key (returns "") before transform --

	t.Run("callback_on_missing_field_receives_empty_string", func(t *testing.T) {
		t.Parallel()
		d := factory(t)
		_, err := d.Create(&TestModel{Name: "Carol", Status: "open", Score: 5})
		if err != nil {
			t.Fatalf("Create: %v", err)
		}

		col := ColWithState[TestModel]("NonExistentField", func(val string, ctx *ctxDriver.TableCell[TestModel]) string {
			// val must be "" since the key has no matching struct field.
			return "computed:" + ctx.Model.Name
		})

		res, err := d.ListQuery(
			[]driver.IDriverColumn[TestModel]{col},
			nil,
			DefaultCtx(),
		)
		if err != nil {
			t.Fatalf("ListQuery: %v", err)
		}
		if len(res.Rows) != 1 {
			t.Fatalf("expected 1 row, got %d", len(res.Rows))
		}
		if res.Rows[0].Data[0] != "computed:Carol" {
			t.Errorf("expected %q, got %q", "computed:Carol", res.Rows[0].Data[0])
		}
	})

	// ---- no callback → raw value unchanged ---------------------------------

	t.Run("no_callback_returns_raw_value", func(t *testing.T) {
		t.Parallel()
		d := factory(t)
		_, err := d.Create(&TestModel{Name: "Dave", Status: "closed", Score: 7})
		if err != nil {
			t.Fatalf("Create: %v", err)
		}

		res, err := d.ListQuery(
			Cols[TestModel](Col[TestModel]("Status")),
			nil,
			DefaultCtx(),
		)
		if err != nil {
			t.Fatalf("ListQuery: %v", err)
		}
		if len(res.Rows) != 1 {
			t.Fatalf("expected 1 row, got %d", len(res.Rows))
		}
		if res.Rows[0].Data[0] != "closed" {
			t.Errorf("expected raw value %q, got %q", "closed", res.Rows[0].Data[0])
		}
	})

	// ---- missing field, no callback → empty string -------------------------

	t.Run("missing_field_no_callback_returns_empty_string", func(t *testing.T) {
		t.Parallel()
		d := factory(t)
		_, err := d.Create(&TestModel{Name: "Eve", Status: "open", Score: 3})
		if err != nil {
			t.Fatalf("Create: %v", err)
		}

		res, err := d.ListQuery(
			Cols[TestModel](Col[TestModel]("NoSuchField")),
			nil,
			DefaultCtx(),
		)
		if err != nil {
			t.Fatalf("ListQuery with missing field: %v", err)
		}
		if len(res.Rows) != 1 {
			t.Fatalf("expected 1 row, got %d", len(res.Rows))
		}
		if res.Rows[0].Data[0] != "" {
			t.Errorf("missing field: expected empty string, got %q", res.Rows[0].Data[0])
		}
	})

	// ---- callback applied to every row in a multi-row result ---------------

	t.Run("callback_applied_to_every_row", func(t *testing.T) {
		t.Parallel()
		d := factory(t)
		_, err := d.Create(
			&TestModel{Name: "Foo", Score: 1},
			&TestModel{Name: "Bar", Score: 2},
			&TestModel{Name: "Baz", Score: 3},
		)
		if err != nil {
			t.Fatalf("Create: %v", err)
		}

		col := ColWithState[TestModel]("Name", func(val string, _ *ctxDriver.TableCell[TestModel]) string {
			return "[" + val + "]"
		})

		res, err := d.ListQuery(
			[]driver.IDriverColumn[TestModel]{col},
			nil,
			DefaultCtx(),
		)
		if err != nil {
			t.Fatalf("ListQuery: %v", err)
		}
		if res.Count != 3 {
			t.Fatalf("expected 3 rows, got %d", res.Count)
		}
		for i, row := range res.Rows {
			if !strings.HasPrefix(row.Data[0], "[") || !strings.HasSuffix(row.Data[0], "]") {
				t.Errorf("row[%d]: callback not applied, got %q", i, row.Data[0])
			}
		}
	})

	// ---- callback on one column does not affect sibling columns ------------

	t.Run("callback_isolated_to_its_column", func(t *testing.T) {
		t.Parallel()
		d := factory(t)
		_, err := d.Create(&TestModel{Name: "Grace", Status: "pending", Score: 9})
		if err != nil {
			t.Fatalf("Create: %v", err)
		}

		nameCol := ColWithState[TestModel]("Name", func(val string, _ *ctxDriver.TableCell[TestModel]) string {
			return "MODIFIED"
		})
		statusCol := Col[TestModel]("Status") // no callback

		res, err := d.ListQuery(
			[]driver.IDriverColumn[TestModel]{nameCol, statusCol},
			nil,
			DefaultCtx(),
		)
		if err != nil {
			t.Fatalf("ListQuery: %v", err)
		}
		if len(res.Rows) != 1 {
			t.Fatalf("expected 1 row, got %d", len(res.Rows))
		}
		if res.Rows[0].Data[0] != "MODIFIED" {
			t.Errorf("Name column: expected %q, got %q", "MODIFIED", res.Rows[0].Data[0])
		}
		if res.Rows[0].Data[1] != "pending" {
			t.Errorf("Status column: expected %q (unmodified), got %q", "pending", res.Rows[0].Data[1])
		}
	})

	// ---- row.ID uses core.GetID, not struct field lookup -------------------
	// This catches the regression where drivers read values["ID"] to set
	// ListQueryResultRow.ID instead of using core.GetID[T](model). A string
	// PK model (like SlugModel) cannot round-trip through values["ID"] because
	// ParseTypeToValues may key the field under "id" or skip it, but core.GetID
	// calls the model's GetID() method directly.

	t.Run("row_id_set_via_core_get_id", func(t *testing.T) {
		t.Parallel()
		d := factory(t)
		created, err := d.Create(&TestModel{Name: "Hank", Score: 11})
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		expectedID := fmt.Sprint(created[0].ID)

		res, err := d.ListQuery(
			Cols[TestModel](Col[TestModel]("Name")),
			nil,
			DefaultCtx(),
		)
		if err != nil {
			t.Fatalf("ListQuery: %v", err)
		}
		if len(res.Rows) != 1 {
			t.Fatalf("expected 1 row, got %d", len(res.Rows))
		}
		if res.Rows[0].ID != expectedID {
			t.Errorf("row.ID: expected %q (from core.GetID), got %q", expectedID, res.Rows[0].ID)
		}
	})
}
