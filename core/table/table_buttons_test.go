package table_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/PuerkitoBio/goquery"

	"github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/table/column/columns"
	"github.com/goiridium/iridium/core/table/filters"
	"github.com/goiridium/iridium/core/table/tableactions"
)

// A button without a type submits the form around it, and an app can put a
// table in a form (fields.Custom renders any component). So the pager, the
// filter and column buttons and the badges of the active filters all have one.
func TestATablesButtonsSubmitNoForm(t *testing.T) {
	defaults.RegisterDefaultViews()
	rows := make([]renderedTableModel, 60)
	for i := range rows {
		rows[i].ID = uint(i + 1)
	}
	definition := table.New[renderedTableModel](slicedriver.New(&rows, nil)).ID("events").Live().
		Columns(columns.NewText[renderedTableModel]("Status").Sortable().Searchable().Toggleable()).
		Filters(filters.NewText[renderedTableModel]("Status").InFilterModal()).
		BulkActions(tableactions.NewBulkAction[renderedTableModel]("archive"))
	resolvable := table.NewTableResolvable("/events", definition)

	for _, target := range []string{"/events", "/events?events_page=2", "/events?events_page=6"} {
		request := httptest.NewRequest(http.MethodGet, target, nil)
		var out bytes.Buffer
		if err := resolvable.ResolveRaw(httptest.NewRecorder(), request).Render(request.Context(), &out); err != nil {
			t.Fatalf("render: %v", err)
		}
		doc, err := goquery.NewDocumentFromReader(&out)
		if err != nil {
			t.Fatal(err)
		}
		// The badges of the active filters are in templates.
		for _, one := range []string{".ir-paginator-btn", ".ir-paginator-page-btn", ".ir-filter-popover-trigger", ".ir-active-filter-badge", ".ir-active-filters-clear"} {
			if doc.Find("button"+one).Length() == 0 {
				t.Errorf("%s: the table shows no %s button", target, one)
			}
		}
		doc.Find("button").Each(func(_ int, button *goquery.Selection) {
			if button.AttrOr("type", "") != "button" {
				markup, _ := goquery.OuterHtml(button)
				t.Errorf("%s: this button submits the form it is in: %.200s", target, markup)
			}
		})
	}
}
