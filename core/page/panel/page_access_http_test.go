package panel_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/page/panel"
	"github.com/iridiumgo/iridium/core/table"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type accessRecord struct {
	ID   uint
	Name string
}

type routedPage interface {
	RegisterRoutes(wrapper.IMux)
}

// serveRoutes registers page (compiling its route first when it is a panel
// page) and serves one request.
func serveRoutes(t *testing.T, page routedPage, method, target string) (*httptest.ResponseRecorder, any) {
	t.Helper()
	defaults.RegisterDefaultViews()
	if compilable, ok := page.(interface{ CompileRoute(string) }); ok {
		compilable.CompileRoute("")
	}
	mux := http.NewServeMux()
	page.RegisterRoutes(wrapper.NewGeneralMux(mux))

	response := httptest.NewRecorder()
	var panicked any
	func() {
		defer func() { panicked = recover() }()
		mux.ServeHTTP(response, httptest.NewRequest(method, target, nil))
	}()
	return response, panicked
}

func deniedPages() map[string]struct {
	page   routedPage
	target string
} {
	batch.RegisterUserType[accessRecord]()
	rows := []accessRecord{{ID: 1, Name: "Ada"}}
	records := slicedriver.NewSliceDriver(&rows, nil)
	deny := func(*ctxPanel.PanelPage) bool { return false }

	return map[string]struct {
		page   routedPage
		target string
	}{
		"custom": {panel.NewCustomPanelPage("Reports", "/reports").CanAccess(deny), "/reports"},
		"panel form": {panel.NewPanelFormPage("Settings", "/settings", form.NewForm[accessRecord](records)).
			CanAccess(deny), "/settings"},
		"panel table": {panel.NewPanelTablePage("People", "/people", table.NewTable[accessRecord](records)).
			CanAccess(deny), "/people"},
		"record": {panel.NewPanelFormRecordPage("Edit", "/{id}/edit", form.NewForm[accessRecord](records)).
			CanAccess(func(*ctxPanel.PanelPageRecord[accessRecord]) bool { return false }), "/1/edit"},
		"form": {panel.NewFormPage("Plain form", "/plain-form", form.NewForm[accessRecord](records)).
			CanAccess(deny), "/plain-form"},
		"table": {panel.NewTablePage("Plain table", "/plain-table", table.NewTable[accessRecord](records)).
			CanAccess(func(*context.Context) bool { return false }), "/plain-table"},
	}
}

// A denied page answered with http.Redirect(w, r, "/", 403): a 403 carrying a
// Location header and an untranslated "Forbidden" link instead of the
// framework's access-denied error that actions and other denials use.
func TestDeniedPagesAnswerWithTheForbiddenError(t *testing.T) {
	for name, test := range deniedPages() {
		t.Run(name, func(t *testing.T) {
			response, panicked := serveRoutes(t, test.page, http.MethodGet, test.target)
			if panicked != nil {
				t.Fatalf("request panicked: %v", panicked)
			}
			if response.Code != http.StatusForbidden {
				t.Fatalf("status = %d, want %d", response.Code, http.StatusForbidden)
			}
			if location := response.Header().Get("Location"); location != "" {
				t.Fatalf("a denial must not carry a Location header, got %q", location)
			}
			if body := response.Body.String(); !strings.Contains(body, "Access denied") {
				t.Fatalf("body = %q, want the translated access-denied error", body)
			}
		})
	}
}
