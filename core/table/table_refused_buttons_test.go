package table_test

import (
	"github.com/goiridium/iridium/bootstrap/auth"
	"html"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/action/actions"
	"github.com/goiridium/iridium/core/context/ctxtable"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/table/column/columns"
	"github.com/goiridium/iridium/core/table/tableactions"
	"github.com/goiridium/iridium/network/wrapper"
)

// renderBody renders the table with its actions registered and returns its
// markup.
func renderBody(t *testing.T, definition *table.TableDefinition[renderedTableModel]) string {
	t.Helper()
	definition.Columns(columns.NewText[renderedTableModel]("Status"))
	defaults.RegisterDefaultViews()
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
	return recorder.Body.String()
}

// renderRows renders the table with its actions registered and returns the
// markup of each row by ID.
func renderRows(t *testing.T, definition *table.TableDefinition[renderedTableModel]) (string, map[string]string) {
	t.Helper()
	body := html.UnescapeString(renderBody(t, definition))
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

// A row, header or grouped action whose Authorize refused the request still showed
// its button, which only answered 403 when clicked. The button is now hidden
// wherever it renders with the context its route checks. A bulk action's Authorize
// needs the selected records, so its button stays and its route refuses.
func TestRefusedActionsShowNoButton(t *testing.T) {
	rows := []renderedTableModel{{ID: 1, Status: "shipped"}, {ID: 2, Status: "pending"}}
	d := slicedriver.New(&rows, nil)
	run := func(*ctxtable.TableRowAction[renderedTableModel]) error { return nil }
	rowOneOnly := func(ctx *ctxtable.TableRowAction[renderedTableModel]) bool {
		return ctx.Model != nil && ctx.Model.ID == 1
	}

	t.Run("row action", func(t *testing.T) {
		_, byID := renderRows(t, table.New[renderedTableModel](d).ID("events").RowActions(
			tableactions.NewRowAction[renderedTableModel]("archive").Driver(d).Callback(run).Authorize(auth.AllowWhen(rowOneOnly)).Shortcut("Shift+A")))
		if !strings.Contains(byID["1"], "/table/actions/1/archive") {
			t.Error("row 1, which Authorize allows, shows no archive button")
		}
		if strings.Contains(byID["2"], "archive") {
			t.Error("row 2, which Authorize refuses, shows the archive button")
		}
	})

	t.Run("grouped action", func(t *testing.T) {
		_, byID := renderRows(t, table.New[renderedTableModel](d).ID("events").RightClickContextMenu().GroupedActions(
			tableactions.NewRowGroupedActions[renderedTableModel]().MenuActions(
				actions.NewMenuAction[*ctxtable.TableRowAction[renderedTableModel], renderedTableModel]("pin").
					Callback(run).Authorize(auth.AllowWhen(rowOneOnly)))))
		if !strings.Contains(byID["1"], "toggleAnchoredRowMenu") || !strings.Contains(byID["1"], "/pin") {
			t.Error("row 1, which Authorize allows, shows no actions menu with pin")
		}
		if strings.Contains(byID["2"], "toggleAnchoredRowMenu") || strings.Contains(byID["2"], "openRowContextMenu") || strings.Contains(byID["2"], "/pin") {
			t.Error("row 2, whose only grouped action Authorize refuses, shows an actions menu")
		}
	})

	t.Run("row click action", func(t *testing.T) {
		definition := table.New[renderedTableModel](d).ID("events")
		definition.RowClickActionResolvable = tableactions.NewRowAction[renderedTableModel]("inspect-row").Driver(d).Callback(run).Authorize(auth.AllowWhen(rowOneOnly))
		_, byID := renderRows(t, definition)
		if !strings.Contains(byID["1"], "inspect-row") {
			t.Error("row 1, which Authorize allows, has no click action")
		}
		if strings.Contains(byID["2"], "inspect-row") {
			t.Error("row 2, which Authorize refuses, has the click action")
		}
	})

	t.Run("header action", func(t *testing.T) {
		body, _ := renderRows(t, table.New[renderedTableModel](d).ID("events").HeaderActions(
			tableactions.NewHeaderAction[renderedTableModel]("export").
				Callback(func(*ctxtable.Table[renderedTableModel]) error { return nil }).
				Authorize(auth.AllowWhen(func(*ctxtable.Table[renderedTableModel]) bool { return false }))))
		if strings.Contains(body, "header-actions/export") {
			t.Error("a header action Authorize refuses shows its button")
		}
	})

	t.Run("a Authorize that panics at render", func(t *testing.T) {
		_, byID := renderRows(t, table.New[renderedTableModel](d).ID("events").RowActions(
			tableactions.NewRowAction[renderedTableModel]("archive").Driver(d).Callback(run).
				Authorize(auth.AllowWhen(func(ctx *ctxtable.TableRowAction[renderedTableModel]) bool {
					if ctx.Model.ID == 2 {
						panic("needs the posted form")
					}
					return true
				}))))
		if !strings.Contains(byID["1"], "/table/actions/1/archive") || strings.Contains(byID["2"], "archive") {
			t.Error("want the button on row 1 only")
		}
	})

	t.Run("bulk action keeps its button", func(t *testing.T) {
		body, _ := renderRows(t, table.New[renderedTableModel](d).ID("events").BulkActions(
			tableactions.NewBulkAction[renderedTableModel]("archive-all").Driver(d).
				Callback(func(*ctxtable.TableBulkAction[renderedTableModel]) error { return nil }).
				Authorize(auth.AllowWhen(func(*ctxtable.TableBulkAction[renderedTableModel]) bool { return false }))))
		if !strings.Contains(body, "bulk-actions/archive-all") {
			t.Error("the bulk action's button is gone; its Authorize needs the selection, so it stays")
		}
	})
}
