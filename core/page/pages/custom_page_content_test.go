package pages_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/network/wrapper"
)

// The stylesheet gives plain HTML a look in the body of a custom page, which
// the app writes itself. A table's and a form's page must not be marked so:
// their bodies are Iridium's components.
func TestOnlyACustomPagesBodyIsMarkedAsTheApps(t *testing.T) {
	defaults.RegisterDefaultViews()
	configureFormState(t)
	rows := []hiddenWidgetRecord{}
	source := slicedriver.New(&rows, nil)
	for name, test := range map[string]struct {
		page   pages.IPanelPage
		marked bool
	}{
		"custom": {pages.NewCustomPanelPage("Page", "/page").Content(templ.Raw("<h1>Notes</h1>")), true},
		"table":  {pages.NewPanelTablePage[hiddenWidgetRecord]("Page", "/page", table.New[hiddenWidgetRecord](source)), false},
		"form":   {pages.NewPanelFormPage[hiddenWidgetRecord]("Page", "/page", form.New[hiddenWidgetRecord](source)), false},
	} {
		t.Run(name, func(t *testing.T) {
			test.page.CompileRoute("")
			mux := http.NewServeMux()
			test.page.RegisterRoutes(wrapper.NewGeneralMux(mux))
			response := httptest.NewRecorder()
			mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/page", nil))
			if response.Code != http.StatusOK {
				t.Fatalf("the page answered %d: %s", response.Code, response.Body)
			}
			if marked := strings.Contains(response.Body.String(), "data-app-content"); marked != test.marked {
				t.Errorf("the page's body is marked as the app's: %v, want %v", marked, test.marked)
			}
		})
	}
}
