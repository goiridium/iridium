package panel_test

import (
	"html"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/context/ctxTable"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	pagepanel "github.com/iridiumgo/iridium/core/page/panel"
	"github.com/iridiumgo/iridium/core/panel"
	"github.com/iridiumgo/iridium/core/resource"
	"github.com/iridiumgo/iridium/core/table"
	tableAction "github.com/iridiumgo/iridium/core/table/action"
	tableComponents "github.com/iridiumgo/iridium/core/table/column/components"
	tableWidget "github.com/iridiumgo/iridium/core/widget/table"
)

type panelWidgetRecord struct {
	ID     uint
	Status string
}

var (
	rowActionURL = regexp.MustCompile(`hx-post="(/[^"?]*/actions/1/(archive|flag))"`)
	tableBase    = regexp.MustCompile(`"basePath":"([^"]*)"`)
)

// Registering the same resource in a second panel compiled its pages again:
// the carried actions were prefixed with the resource slug a second time and
// each widget's slug with the page slug a second time. Both panels then
// rendered those doubled URLs, which the first panel never registered, so its
// row actions and its table widget answered 404.
func TestResourceRegisteredInTwoPanelsServesItsRenderedURLsInBoth(t *testing.T) {
	defaults.RegisterDefaultViews()
	batch.RegisterTableViews[panelWidgetRecord]()
	rows := []panelWidgetRecord{{ID: 1, Status: "open"}}
	ran := map[string]int{}
	newTable := func(action string) *table.TableDefinition[panelWidgetRecord] {
		return table.NewTable[panelWidgetRecord](nil).
			Driver(slicedriver.NewSliceDriver(&rows, nil)).
			Columns(tableComponents.NewTextColumnResolvable[panelWidgetRecord]("Status")).
			RowActions(tableAction.NewRowActionResolvable[panelWidgetRecord](action, nil).
				Callback(func(*ctxTable.TableRowAction[panelWidgetRecord]) error {
					ran[action]++
					return nil
				}))
	}
	orders := resource.NewResource[panelWidgetRecord]("Orders").Pages(
		pagepanel.NewPanelTablePage[panelWidgetRecord]("list", "list", newTable("archive")).
			HeaderWidgets(tableWidget.NewTableWidgetResolvable("recent", newTable("flag"))),
	)

	panels := map[string]*http.ServeMux{"/admin": http.NewServeMux(), "/staff": http.NewServeMux()}
	panel.NewPanel(panels["/admin"]).Path("admin").PanelItems(orders).RegisterRoutes()
	panel.NewPanel(panels["/staff"]).Path("staff").PanelItems(orders).RegisterRoutes()

	for prefix, mux := range panels {
		serve := func(method, target string) int {
			request := httptest.NewRequest(method, target, nil)
			request.Header.Set("HX-Request", "true")
			response := httptest.NewRecorder()
			mux.ServeHTTP(response, request)
			return response.Code
		}
		page := httptest.NewRecorder()
		mux.ServeHTTP(page, httptest.NewRequest(http.MethodGet, prefix+"/orders/list", nil))
		body := html.UnescapeString(page.Body.String())

		actions := rowActionURL.FindAllStringSubmatch(body, -1)
		if len(actions) != 2 {
			t.Fatalf("%s: found %d row action URLs, want archive and flag", prefix, len(actions))
		}
		for _, action := range actions {
			before := ran[action[2]]
			if code := serve(http.MethodPost, action[1]); code != http.StatusOK || ran[action[2]] != before+1 {
				t.Errorf("%s: POST %s (rendered): status %d, want the %s action to run", prefix, action[1], code, action[2])
			}
		}
		for _, base := range tableBase.FindAllStringSubmatch(body, -1) {
			if code := serve(http.MethodGet, base[1]+"/table/data"); code != http.StatusOK {
				t.Errorf("%s: GET %s/table/data (rendered): status %d, want 200", prefix, base[1], code)
			}
		}
	}
}
