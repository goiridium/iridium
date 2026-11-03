package panel_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
	"github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/page/panel"
	"github.com/iridiumgo/iridium/core/table"
	tableComponents "github.com/iridiumgo/iridium/core/table/column/components"
	"github.com/iridiumgo/iridium/core/table/filter"
	tableWidget "github.com/iridiumgo/iridium/core/widget/table"
	"github.com/iridiumgo/iridium/network/wrapper"
)

// A table widget showed two borders: the table's own card inside a second
// bordered, shadowed card. A tab filter above the table sat in the outer card.
// The table's card is now the only one, as on a table page.
func TestTableWidgetDrawsOneCard(t *testing.T) {
	defaults.RegisterDefaultViews()
	configureFormState(t)
	rows := []hiddenWidgetRecord{{ID: 1, Status: "open"}}
	widget := tableWidget.NewTableWidgetResolvable("orders", table.NewTable[hiddenWidgetRecord](slicedriver.NewSliceDriver(&rows, nil)).
		Columns(tableComponents.NewTextColumnResolvable[hiddenWidgetRecord]("Status")).
		Filters(filter.NewTabFilterResolvable[hiddenWidgetRecord]("Status").AboveTable().
			Tabs([]collections.Pair[string, string]{{Key: "open", Value: "Open"}}))).
		Label("Orders")

	page := panel.NewCustomPanelPage("Reports", "/reports").HeaderWidgets(widget)
	page.CompileRoute("")
	mux := http.NewServeMux()
	page.RegisterRoutes(wrapper.NewGeneralMux(mux))
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/reports", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("status %d, want 200", response.Code)
	}
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(response.Body.String()))
	if err != nil {
		t.Fatal(err)
	}
	container := doc.Find(".ir-table-container")
	if container.Length() != 1 {
		t.Fatalf("found %d table containers, want 1", container.Length())
	}
	container.Parents().Each(func(_ int, parent *goquery.Selection) {
		class, _ := parent.Attr("class")
		for _, c := range strings.Fields(class) {
			if c == "border" || c == "shadow-sm" {
				t.Errorf("the table's card sits inside another card: %q", class)
			}
		}
	})
}
