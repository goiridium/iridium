package column_test

import (
	"reflect"
	"testing"

	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/table/column"
	"github.com/goiridium/iridium/core/table/column/columns"
	"github.com/goiridium/iridium/internal/registry"
)

type searchModel struct{ Id uint }

func (m searchModel) GetID() uint { return m.Id }

// TestStateCallbackNotReapplied is a regression test for the table double-resolution
// bug: the column's StateFn is applied once by table core while building each row's
// data, so by the time the cell resolver runs ctx.Value already holds the resolved
// value. The resolver must surface that value verbatim and must NOT invoke the
// callback again (which previously fed a callback its own prior output, e.g.
// 1 -> "ASI" in the driver, then "ASI" -> "Unknown" here).
func TestStateCallbackNotReapplied(t *testing.T) {
	column.RegisterColumnResolvers[searchModel]()
	column.RegisterColumnCellResolvers[searchModel]()

	calls := 0
	col := column.NewColumn[searchModel]("service")
	col.StateCallbackFn = func(val string, _ *ctxdriver.TableCell[searchModel]) string {
		calls++
		// A callback that would corrupt its own output if run twice.
		switch val {
		case "1":
			return "ASI"
		default:
			return "Unknown"
		}
	}

	// Simulate table core having already applied the callback: ctx.Value is the
	// resolved value ("ASI"), exactly as table_resolvers.go feeds it per cell.
	ctx := &ctxdriver.TableCell[searchModel]{Value: "ASI", Model: &searchModel{Id: 1}}
	instance := col.Resolve(ctx)

	if calls != 0 {
		t.Fatalf("expected StateFn to NOT be re-applied at the cell resolver, but it ran %d time(s)", calls)
	}
	if instance.ValueStr != "ASI" {
		t.Fatalf("expected cell value to remain %q (single resolution), got %q", "ASI", instance.ValueStr)
	}
}

func TestColumnSizingConfiguration(t *testing.T) {
	resolvable := columns.NewText[searchModel]("description").
		Resizable().
		MaxTextWidth(320)

	if resolvable.MaxTextWidthPxInt != 320 {
		t.Fatalf("expected max text width 320, got %d", resolvable.MaxTextWidthPxInt)
	}
	instance := column.ColumnInstance[searchModel]{
		ColumnConcrete: column.ColumnConcrete[searchModel]{
			Key:               "description",
			MaxTextWidthPxInt: 320,
		},
	}
	attributes := instance.GetCellAttributes()
	if attributes["data-max-text-width"] != "320" {
		t.Fatalf("expected sizing attributes on the cell, got %#v", attributes)
	}
}

// A column without a label was headed with its key: "PublishedAt",
// "Address.City".
func TestAHeadingThatIsNotSetIsTheKeyInWords(t *testing.T) {
	for key, want := range map[string]string{
		"PublishedAt":  "Published at",
		"CategoryID":   "Category ID",
		"Address.City": "City",
		"Total (CAD)":  "Total (CAD)",
	} {
		if got := column.NewColumn[searchModel](key).GetLabel(); got != want {
			t.Errorf("NewColumn(%q) is headed %q, want %q", key, got, want)
		}
		if got := columns.NewText[searchModel](key).LabelStr.Get(&ctxdriver.Column{}); got != want {
			t.Errorf("NewText(%q) is headed %q, want %q", key, got, want)
		}
	}
	if got := columns.NewText[searchModel]("PublishedAt").Label("PublishedAt").LabelStr.Get(&ctxdriver.Column{}); got != "PublishedAt" {
		t.Errorf("the app's own heading became %q", got)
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

}

func TestClickToCopyAttributes(t *testing.T) {
	cell := column.ColumnCellConcrete[searchModel]{ClickToCopyBool: true}
	attributes := cell.CopyAttributes("ASI-42")

	if attributes["data-copy-value"] != "ASI-42" {
		t.Fatalf("expected the displayed value to be copied, got %v", attributes["data-copy-value"])
	}
	if attributes["@click.capture.stop.prevent"] != "copyColumnValue" {
		t.Fatal("expected click-to-copy to take control of the cell click")
	}
}

// NewColumn made a sortable column with a "w-4" width, while a resolved
// column is sortable only after Sortable(), and no view read the width. It
// takes a resolved column's defaults, and the width is gone.
func TestNewColumnHasAResolvedColumnsDefaults(t *testing.T) {
	column.RegisterColumnResolvers[searchModel]()
	resolved, err := registry.ResolveConcreteWithContext[*column.ColumnResolvable[searchModel], *column.ColumnConcrete[searchModel]](
		&ctxdriver.Column{}, resolvers.BaseColumnResolver, column.NewColumnResolvable[searchModel]("name"),
	)
	if err != nil {
		t.Fatal(err)
	}
	built := column.NewColumn[searchModel]("name")
	if built.IsSortable() != resolved.IsSortable() || built.IsSearchable() != resolved.IsSearchable() {
		t.Errorf("NewColumn sortable %t, searchable %t; a resolved column %t, %t",
			built.IsSortable(), built.IsSearchable(), resolved.IsSortable(), resolved.IsSearchable())
	}
	if _, ok := reflect.TypeOf(built).MethodByName("GetWidth"); ok {
		t.Error("columns still have a GetWidth no view reads")
	}
}
