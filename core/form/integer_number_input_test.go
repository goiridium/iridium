package form_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	viewdefaults "github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/network/wrapper"
)

// A number input holding an int model field (Number() on Count) kept the
// default 0.01 step, so the browser let the user enter 1.5, the server's step
// rules accepted it, and storing it then failed with the generic "Please
// enter a valid value". The input now steps by 1 and refuses a fraction as an
// integer.
func TestNumberInputOnAnIntegerFieldTakesWholeNumbers(t *testing.T) {
	for _, tc := range []struct {
		value    string
		accepted bool
	}{{"1.5", false}, {"7", true}} {
		t.Run(tc.value, func(t *testing.T) {
			configureStatefulForms(t)
			batch.RegisterUserType[steppedModel]()
			viewdefaults.RegisterDefaultViews()
			rows := []steppedModel{{ID: 1, Count: 5}}
			definition := form.NewForm[steppedModel](slicedriver.NewSliceDriver(&rows, nil)).
				FEID("whole").
				Operation("edit").
				Schema(components.NewInputResolvable[steppedModel, string]("Count").Number())
			resolvable := form.NewFormResolvable("whole/{id}", definition)
			mux := http.NewServeMux()
			form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
			initial := httptest.NewRequest(http.MethodGet, "/whole/1/form", nil)
			initial.SetPathValue("id", "1")
			checkpoint, cookies := renderStatefulFormRequest(t, resolvable, initial)
			for _, f := range checkpoint.FieldsArr {
				if input, ok := f.(*components.InputConcrete); ok && input.NumericStepFlt != 1 {
					t.Fatalf("the Count input renders step %v, want 1", input.NumericStepFlt)
				}
			}

			request := statefulFormRequest[steppedModel](t, http.MethodPost, "/whole/1/form/action?feid=whole", checkpoint, cookies, "",
				url.Values{"Count": {tc.value}}, []string{"Count"}, nil)
			request.Header.Set("HX-Request", "true")
			request.Header.Set("HX-Current-URL", "/whole/1/edit")
			response := httptest.NewRecorder()
			mux.ServeHTTP(response, request)

			if tc.accepted {
				if response.Code != http.StatusOK || rows[0].Count != 7 {
					t.Fatalf("Count=7: status %d, rows %+v", response.Code, rows)
				}
				return
			}
			if response.Code != http.StatusUnprocessableEntity || !strings.Contains(response.Body.String(), "Must be an integer") {
				t.Fatalf("Count=1.5: status %d, want 422 with the integer message; body %q", response.Code, firstBodyLine(response.Body.String()))
			}
			if rows[0].Count != 5 {
				t.Fatalf("Count=1.5 changed the record: %+v", rows)
			}
		})
	}
}
