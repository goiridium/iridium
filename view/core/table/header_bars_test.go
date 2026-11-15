package table_test

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/context/ctxDriver"
	"github.com/goiridium/iridium/core/iridium/id"
	coretable "github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/table/column"
	"github.com/goiridium/iridium/core/table/column/components"
	"github.com/goiridium/iridium/core/table/config"
	tableview "github.com/goiridium/iridium/view/core/table"
)

// The container's rounded corners don't clip its rows, so the stylesheet
// rounds the first row that paints a background: the column header, or the
// active filters above it. It can only do so when the container says that no
// title or top bar sits above them, and the rows that can open above the
// header say where they are.
func TestTheContainerSaysWhenNoHeaderBarSitsAboveItsRows(t *testing.T) {
	viewdefaults.RegisterDefaultViews()
	name := components.NewTextColumnResolvable[struct{}]("Name").Sortable().Resolve(&ctxDriver.Column{})
	instance := func(change func(*coretable.TableInstance)) *coretable.TableInstance {
		table := &coretable.TableInstance{
			FEIDable:                id.StaticFEIDable("cities"),
			Columns:                 []column.IColumnHeader{name},
			ActiveFilterPositionStr: config.ActiveFilterHeader,
			BulkActionPositionStr:   config.BulkActionsHeader,
		}
		if change != nil {
			change(table)
		}
		return table
	}
	cases := []struct {
		name  string
		table *coretable.TableInstance
		bare  bool
	}{
		{"no title or top bar", instance(nil), true},
		{"a title", instance(func(table *coretable.TableInstance) { table.Title = "Cities" }), false},
		{"a search box", instance(func(table *coretable.TableInstance) { table.Searchable = true }), false},
	}
	for _, c := range cases {
		var out bytes.Buffer
		if err := tableview.NewTable(c.table).Component().Render(context.Background(), &out); err != nil {
			t.Fatalf("%s: render: %v", c.name, err)
		}
		doc, err := goquery.NewDocumentFromReader(strings.NewReader(out.String()))
		if err != nil {
			t.Fatalf("%s: parse: %v", c.name, err)
		}
		if got := doc.Find(".ir-table-container[data-no-header-bars]").Length() == 1; got != c.bare {
			t.Errorf("%s: data-no-header-bars present = %v, want %v", c.name, got, c.bare)
		}
		if doc.Find(`[data-table-bar="header"] > .ir-active-filters-container`).Length() != 1 {
			t.Errorf("%s: the active filters above the header are not marked as a header bar", c.name)
		}
	}
}
