package column_test

import (
	"testing"

	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/table/column"
)

type searchModel struct{ Id uint }

func (m searchModel) GetId() uint { return m.Id }

// TestStateCallbackNotReapplied is a regression test for the table double-resolution
// bug: the column's StateFn is applied ONCE by the driver while building each row's
// data, so by the time the cell resolver runs ctx.Value already holds the resolved
// value. The resolver must surface that value verbatim and must NOT invoke the
// callback again (which previously fed a callback its own prior output, e.g.
// 1 -> "ASI" in the driver, then "ASI" -> "Unknown" here).
func TestStateCallbackNotReapplied(t *testing.T) {
	column.RegisterColumnResolvers[searchModel, any, any]()
	column.RegisterColumnCellResolvers[searchModel]()

	calls := 0
	col := column.NewColumn[searchModel]("service")
	col.StateCallbackFn = func(val string, _ *ctxDriver.TableCell[searchModel]) string {
		calls++
		// A callback that would corrupt its own output if run twice.
		switch val {
		case "1":
			return "ASI"
		default:
			return "Unknown"
		}
	}

	// Simulate the driver having already applied the callback: ctx.Value is the
	// resolved value ("ASI"), exactly as table_resolvers.go feeds it per cell.
	ctx := &ctxDriver.TableCell[searchModel]{Value: "ASI", Model: &searchModel{Id: 1}}
	instance := col.Resolve(ctx)

	if calls != 0 {
		t.Fatalf("expected StateFn to NOT be re-applied at the cell resolver, but it ran %d time(s)", calls)
	}
	if instance.ValueStr != "ASI" {
		t.Fatalf("expected cell value to remain %q (single resolution), got %q", "ASI", instance.ValueStr)
	}
}

func TestColumnIsSearchable(t *testing.T) {
	t.Run("not searchable by default", func(t *testing.T) {
		c := column.NewColumn[searchModel]("name")
		if c.IsSearchable() {
			t.Error("a fresh column should not be searchable")
		}
	})

	t.Run("explicit Searchable flag", func(t *testing.T) {
		c := column.NewColumn[searchModel]("name")
		c.SearchableBool = true
		if !c.IsSearchable() {
			t.Error("expected column to be searchable when SearchableBool is set")
		}
	})

	t.Run("custom search query implies searchable", func(t *testing.T) {
		// Regression: SearchQueryUsing(...) sets UsingCustomSearchQueryBool but
		// not SearchableBool. The driver gates on IsSearchable(), so an
		// anonymous (StateFn) column with only a custom query would be skipped.
		c := column.NewColumn[searchModel]("computed")
		c.UsingCustomSearchQueryBool = true
		if !c.IsSearchable() {
			t.Error("a column with a custom search query must report as searchable")
		}
	})
}
