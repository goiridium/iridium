package table_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"

	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/table/column/columns"
	"github.com/goiridium/iridium/core/table/config"
	"github.com/goiridium/iridium/core/table/tableactions"
	"github.com/goiridium/iridium/internal/apptest"
)

// selectionTable renders a table of three rows at path, in locale.
func selectionTable(t *testing.T, locale, path string, build func(*table.TableDefinition[countedRow])) *goquery.Document {
	t.Helper()
	body := localizedTable(t, locale, path, []countedRow{{ID: 1}, {ID: 2}, {ID: 3}}, func(definition *table.TableDefinition[countedRow]) {
		definition.Columns(columns.NewText[countedRow]("Price")).PerPage(2)
		build(definition)
	})
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	return doc
}

// A bar right above the rows counts those selected and offers to select every
// row that matches. A table has it wherever its bulk actions are, and when a
// click on a row selects it. It is closed until a row is selected.
func TestATableWhoseRowsCanBeSelectedHasASelectionBar(t *testing.T) {
	withBulkActions := func(position config.BulkActionsPosition) func(*table.TableDefinition[countedRow]) {
		return func(d *table.TableDefinition[countedRow]) {
			d.BulkActions(tableactions.NewBulkAction[countedRow]("archive")).BulkActionPosition(position)
		}
	}
	for name, c := range map[string]struct {
		build func(*table.TableDefinition[countedRow])
		// above is whether the bulk actions open above the bar.
		bar, above bool
	}{
		"bulk actions in the header": {withBulkActions(config.BulkActionsHeader), true, true},
		"bulk actions in the footer": {withBulkActions(config.BulkActionsFooter), true, false},
		"hidden bulk actions":        {withBulkActions(config.BulkActionsHidden), true, false},
		"click to select":            {func(d *table.TableDefinition[countedRow]) { d.ClickToSelect() }, true, false},
		"nothing to select for":      {func(*table.TableDefinition[countedRow]) {}, false, false},
	} {
		t.Run(name, func(t *testing.T) {
			doc := selectionTable(t, "en", "/posts/table/data", c.build)
			bar := doc.Find(".ir-table-content-wrapper").Prev().Filter("[data-table-selection-bar]")
			if found := doc.Find("[data-table-selection-bar]").Length() == 1; found != c.bar || found != (bar.Length() == 1) {
				t.Fatalf("a selection bar: %v, right above the rows: %v, want %v", found, bar.Length() == 1, c.bar)
			}
			bulk := bar.Prev().Filter(`[data-table-bar="header"]`)
			if (bulk.Length() == 1) != c.above {
				t.Errorf("bulk actions right above the bar: %v, want %v", bulk.Length() == 1, c.above)
			}
			for _, closed := range []*goquery.Selection{bulk, bar.Find(".ir-table-selection-actions")} {
				if _, closes := closed.Attr("hidden"); closed.Length() == 1 && !closes {
					t.Errorf("%s is open before a row is selected", closed.AttrOr("class", "the bulk actions' bar"))
				}
			}
			if !c.bar {
				return
			}
			if _, open := bar.Attr("data-table-bar"); open {
				t.Error("the bar is open before a row is selected")
			}
			if status := bar.Find(`[role="status"]`); status.Length() != 1 || status.Text() != "" {
				t.Errorf("%d statuses, reading %q, want an empty one", status.Length(), status.Text())
			}
			if got := strings.TrimSpace(bar.Find("button").First().Text()); got != "Remove selections" {
				t.Errorf("the bar's first button reads %q, want Remove selections", got)
			}
		})
	}
}

// "Select all" takes as many rows as a bulk action does, which the app sets.
// The page's script counts with the limit, and the greyed button's text gives
// it in the reader's language.
func TestTheSelectionBarKnowsTheAppsLimit(t *testing.T) {
	previous := apptest.Config().BulkActionMaxSelection
	t.Cleanup(func() { apptest.Config().BulkActionMaxSelection = previous })
	apptest.Config().BulkActionMaxSelection = 2500
	build := func(d *table.TableDefinition[countedRow]) { d.ClickToSelect() }

	doc := selectionTable(t, "de", "/posts/table", build)
	var client struct {
		SelectionLimit int `json:"selectionLimit"`
	}
	if err := json.Unmarshal([]byte(doc.Find("[data-table-root]").AttrOr("data-table-config", "")), &client); err != nil {
		t.Fatal(err)
	}
	if client.SelectionLimit != 2500 {
		t.Errorf("the script's limit is %d, want 2500", client.SelectionLimit)
	}
	reason := doc.Find("#selection-limit-posts [aria-label]").AttrOr("aria-label", "")
	if want := "Zu viele Zeilen, um sie auf einmal auszuwählen. Limit: 2.500"; reason != want {
		t.Errorf("the button is greyed because %q, want %q", reason, want)
	}
}

// A live update of a paged table renders its rows and its footer, not the
// content around them, so the footer brings the count "Select all" gives.
func TestALiveUpdateBringsThePagedTablesTotal(t *testing.T) {
	doc := selectionTable(t, "en", "/posts/table/row?live_refresh=true&feid=posts&per_page=2", func(d *table.TableDefinition[countedRow]) {
		d.ClickToSelect().Live()
	})
	if got := doc.Find("#table-footer-posts").AttrOr("data-total-records", ""); got != "3" {
		t.Errorf("the footer's total is %q, want 3", got)
	}
}
