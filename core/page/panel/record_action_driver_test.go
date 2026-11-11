package panel

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/goiridium/iridium/core/context/ctxPanel"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/form"
	corePage "github.com/goiridium/iridium/core/page"
	"github.com/goiridium/iridium/network/wrapper"
)

// A record page's header action without a driver of its own answered every
// click with a 500 ("record action requires a driver"), although the page's
// form has one. It loads its record with the form's driver.
func TestRecordPageHeaderActionsUseTheFormsDriver(t *testing.T) {
	rows := []campusRoom{{ID: "1", Name: "Lab"}}
	var archived *campusRoom
	action := corePage.NewHeaderRecordActionResolvable[campusRoom]("archive").
		Callback(func(ctx *ctxPanel.PanelPageRecord[campusRoom]) error {
			archived = ctx.Model
			return nil
		})
	page := NewPanelFormRecordPage("Edit", "/{id}/edit", form.NewForm[campusRoom](slicedriver.NewSliceDriver(&rows, nil))).
		HeaderActions(action)
	page.CompileRoute("")
	mux := http.NewServeMux()
	page.RegisterRoutes(wrapper.NewGeneralMux(mux))

	request := httptest.NewRequest(http.MethodPost, "/1/edit/header-actions/archive", nil)
	request.Header.Set("HX-Request", "true")
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	if response.Code != http.StatusOK || archived == nil || archived.Name != "Lab" {
		t.Fatalf("status %d, record %+v; want the action run on record 1", response.Code, archived)
	}
}
