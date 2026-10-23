package table_test

import (
	"html"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/context/ctxTable"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/table"
	tableAction "github.com/iridiumgo/iridium/core/table/action"
	tableComponents "github.com/iridiumgo/iridium/core/table/column/components"
	"github.com/iridiumgo/iridium/network/wrapper"
)

// renderRows renders the table with its actions registered and returns the
// markup of each row by ID.
func renderRows(t *testing.T, definition *table.TableDefinition[renderedTableModel]) (string, map[string]string) {
	t.Helper()
	definition.Columns(tableComponents.NewTextColumnResolvable[renderedTableModel]("Status"))
	defaults.RegisterDefaultViews()
	batch.RegisterTableViews[renderedTableModel]()
	mux := http.NewServeMux()
	definition.Actionable.Execute(wrapper.NewGeneralMux(mux))
	table.NewTableResolvable("/events", definition).RegisterRoutes(wrapper.NewGeneralMux(mux))
	recorder := httptest.NewRecorder()
	func() {
		defer func() {
			if recovered := recover(); recovered != nil {
				t.Fatalf("rendering the table panicked: %v", recovered)
			}
		}()
		mux.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/events/table", nil))
	}()
	if recorder.Code != http.StatusOK {
		t.Fatalf("status %d, want 200", recorder.Code)
	}
	body := html.UnescapeString(recorder.Body.String())
	rows := map[string]string{}
	for _, part := range strings.Split(body, "<tr")[1:] {
		for _, id := range []string{"1", "2"} {
			if strings.Contains(part, `data-row-id="`+id+`"`) {
				rows[id] = part
			}
		}
	}
	if len(rows) != 2 {
		t.Fatalf("found rows %v, want 1 and 2", rows)
	}
	return body, rows
}

// A row, header or grouped action whose Can refused the request still showed
// its button, which only answered 403 when clicked. The button is now hidden
// wherever it renders with the context its route checks. A bulk action's Can
// needs the selected records, so its button stays and its route refuses.
func TestRefusedActionsShowNoButton(t *testing.T) {
	rows := []renderedTableModel{{ID: 1, Status: "shipped"}, {ID: 2, Status: "pending"}}
	d := slicedriver.NewSliceDriver(&rows, nil)
	run := func(*ctxTable.TableRowAction[renderedTableModel]) error { return nil }
	rowOneOnly := func(ctx *ctxTable.TableRowAction[renderedTableModel]) bool {
		return ctx.Model != nil && ctx.Model.ID == 1
	}

	t.Run("row action", func(t *testing.T) {
		_, byID := renderRows(t, table.NewTable[renderedTableModel](d).FEID("events").RowActions(
			tableAction.NewRowActionResolvable[renderedTableModel]("archive", d).Callback(run).Can(rowOneOnly).Shortcut("Shift+A")))
		if !strings.Contains(byID["1"], "/table/actions/1/archive") {
			t.Error("row 1, which Can allows, shows no archive button")
		}
		if strings.Contains(byID["2"], "archive") {
			t.Error("row 2, which Can refuses, shows the archive button")
		}
	})

	t.Run("grouped action", func(t *testing.T) {
		_, byID := renderRows(t, table.NewTable[renderedTableModel](d).FEID("events").RightClickContextMenu().GroupedActions(
			tableAction.NewRowGroupedActionsResolvable[renderedTableModel]().MenuActions(
				actions.NewMenuActionResolvable[*ctxTable.TableRowAction[renderedTableModel], renderedTableModel]("pin").
					Callback(run).Can(rowOneOnly))))
		if !strings.Contains(byID["1"], "toggleAnchoredRowMenu") || !strings.Contains(byID["1"], "/pin") {
			t.Error("row 1, which Can allows, shows no actions menu with pin")
		}
		if strings.Contains(byID["2"], "toggleAnchoredRowMenu") || strings.Contains(byID["2"], "openRowContextMenu") || strings.Contains(byID["2"], "/pin") {
			t.Error("row 2, whose only grouped action Can refuses, shows an actions menu")
		}
	})

	t.Run("row click action", func(t *testing.T) {
		definition := table.NewTable[renderedTableModel](d).FEID("events")
		definition.RowClickActionResolvable = tableAction.NewRowActionResolvable[renderedTableModel]("inspect-row", d).Callback(run).Can(rowOneOnly)
		_, byID := renderRows(t, definition)
		if !strings.Contains(byID["1"], "inspect-row") {
			t.Error("row 1, which Can allows, has no click action")
		}
		if strings.Contains(byID["2"], "inspect-row") {
			t.Error("row 2, which Can refuses, has the click action")
		}
	})

	t.Run("header action", func(t *testing.T) {
		body, _ := renderRows(t, table.NewTable[renderedTableModel](d).FEID("events").HeaderActions(
			tableAction.NewHeaderActionResolvable[renderedTableModel]("export").
				Callback(func(*ctxTable.Table[renderedTableModel]) error { return nil }).
				Can(func(*ctxTable.Table[renderedTableModel]) bool { return false })))
		if strings.Contains(body, "header-actions/export") {
			t.Error("a header action Can refuses shows its button")
		}
	})

	t.Run("a Can that panics at render", func(t *testing.T) {
		_, byID := renderRows(t, table.NewTable[renderedTableModel](d).FEID("events").RowActions(
			tableAction.NewRowActionResolvable[renderedTableModel]("archive", d).Callback(run).
				Can(func(ctx *ctxTable.TableRowAction[renderedTableModel]) bool {
					if ctx.Model.ID == 2 {
						panic("needs the posted form")
					}
					return true
				})))
		if !strings.Contains(byID["1"], "/table/actions/1/archive") || strings.Contains(byID["2"], "archive") {
			t.Error("want the button on row 1 only")
		}
	})

	t.Run("bulk action keeps its button", func(t *testing.T) {
		body, _ := renderRows(t, table.NewTable[renderedTableModel](d).FEID("events").BulkActions(
			tableAction.NewBulkActionResolvable[renderedTableModel]("archive-all", d).
				Callback(func(*ctxTable.TableBulkAction[renderedTableModel]) error { return nil }).
				Can(func(*ctxTable.TableBulkAction[renderedTableModel]) bool { return false })))
		if !strings.Contains(body, "bulk-actions/archive-all") {
			t.Error("the bulk action's button is gone; its Can needs the selection, so it stays")
		}
	})
}
