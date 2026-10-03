package table_test

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
	viewdefaults "github.com/iridiumgo/iridium/bootstrap/views/defaults"
	coretable "github.com/iridiumgo/iridium/core/table"
	tableview "github.com/iridiumgo/iridium/view/core/table"
)

// A row's selection box was "select-<row id>": two tables on one page
// showing the same record (a widget and a list) rendered the same id.
func TestRowSelectionBoxIDsIncludeTheTable(t *testing.T) {
	viewdefaults.RegisterDefaultViews()
	ids := map[string]bool{}
	for _, table := range []string{"events", "events-widget"} {
		row := &coretable.TableRowInstance[struct{}]{ID: "42", TableFEID: table, IsSelectable: true}
		var out bytes.Buffer
		if err := tableview.NewTableRow(row).Component().Render(context.Background(), &out); err != nil {
			t.Fatalf("render: %v", err)
		}
		doc, err := goquery.NewDocumentFromReader(strings.NewReader(out.String()))
		if err != nil {
			t.Fatalf("parse: %v", err)
		}
		id, _ := doc.Find("[data-table-select-row]").Attr("id")
		if id == "" || ids[id] {
			t.Errorf("table %s: selection box id %q is empty or already used", table, id)
		}
		ids[id] = true
	}
}
