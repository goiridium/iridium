package panel_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	pagepanel "github.com/iridiumgo/iridium/core/page/panel"
	"github.com/iridiumgo/iridium/core/panel"
	"github.com/iridiumgo/iridium/core/table"
	tableComponents "github.com/iridiumgo/iridium/core/table/column/components"
)

// Only this test uses the type, so nothing else registers it.
type unregisteredTableRecord struct {
	ID        uint
	Reference string
}

// A table's views are registered per model type, and only an explicit
// batch.RegisterUserType call did that, so a table page for a model the app
// never registered rendered without its table and its rows answered 500.
func TestTablePageServesRowsWithoutRegisteringTheModel(t *testing.T) {
	defaults.RegisterDefaultViews()
	rows := []unregisteredTableRecord{{ID: 1, Reference: "A-1001"}}
	definition := table.NewTable[unregisteredTableRecord](slicedriver.NewSliceDriver(&rows, nil)).
		Columns(tableComponents.NewTextColumnResolvable[unregisteredTableRecord]("Reference"))
	mux := http.NewServeMux()
	panel.NewPanel(mux).Path("admin").
		PanelItems(pagepanel.NewPanelTablePage[unregisteredTableRecord]("orders", "orders", definition)).
		RegisterRoutes()

	request := httptest.NewRequest(http.MethodGet, "/admin/orders/table/data", nil)
	request.Header.Set("HX-Request", "true")
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), "A-1001") {
		t.Fatalf("table rows: status %d, want 200 with the row:\n%s", response.Code, response.Body.String())
	}
}
