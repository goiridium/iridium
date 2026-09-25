package form_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	viewdefaults "github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type clearedTimeModel struct {
	ID    uint
	DueAt *time.Time
}

// Clearing an optional date and saving must store no date. The empty value
// was decoded as a pointer to the zero time, so the record got 0001-01-01.
func TestClearingAnOptionalTimeSavesNil(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[clearedTimeModel]()
	viewdefaults.RegisterDefaultViews()

	due := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	rows := []clearedTimeModel{{ID: 1, DueAt: &due}}
	definition := form.NewForm[clearedTimeModel](slicedriver.NewSliceDriver(&rows, nil)).
		FEID("cleared").
		Operation("edit").
		Schema(components.NewTimeResolvable[clearedTimeModel, *time.Time]("DueAt"))
	resolvable := form.NewFormResolvable("cleared/{id}", definition)
	mux := http.NewServeMux()
	form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))

	initial := httptest.NewRequest(http.MethodGet, "/cleared/1/form", nil)
	initial.SetPathValue("id", "1")
	checkpoint, cookies := renderStatefulFormRequest(t, resolvable, initial)
	request := statefulFormRequest[clearedTimeModel](t, http.MethodPost, "/cleared/1/form/action?feid=cleared", checkpoint, cookies, "",
		url.Values{"DueAt": {""}}, []string{"DueAt"}, nil)
	request.Header.Set("HX-Request", "true")
	request.Header.Set("HX-Current-URL", "/cleared/1/edit")
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("save: status %d, body %q", response.Code, firstBodyLine(response.Body.String()))
	}
	if rows[0].DueAt != nil {
		t.Fatalf("DueAt = %v, want nil", rows[0].DueAt)
	}
}
