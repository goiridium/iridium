package form_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	viewdefaults "github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type rvSteppedModel struct {
	ID     uint
	Amount float64
}

func (m rvSteppedModel) GetID() uint { return m.ID }

// Reviewer probe: with a minimum that has more decimal places than the step,
// the browser's steps (min + n*step) carry the minimum's decimals; the
// Decimals rule derived from the step alone refuses them.
func TestReviewerStepFromAMinimumWithDecimals(t *testing.T) {
	for name, tc := range map[string]struct {
		schema field.IFormFieldResolvable[rvSteppedModel]
		value  string
	}{
		"number MinValue(0.5) NumericStep(1), browser offers 1.5": {
			schema: components.NewInputResolvable[rvSteppedModel, float64]("Amount").Number().MinValue(0.5).NumericStep(1),
			value:  "1.5",
		},
		"number MinValue(0.25) NumericStep(0.5), browser offers 0.75": {
			schema: components.NewInputResolvable[rvSteppedModel, float64]("Amount").Number().MinValue(0.25).NumericStep(0.5),
			value:  "0.75",
		},
	} {
		t.Run(name, func(t *testing.T) {
			configureStatefulForms(t)
			batch.RegisterUserType[rvSteppedModel]()
			viewdefaults.RegisterDefaultViews()
			rows := []rvSteppedModel{{ID: 1, Amount: 0}}
			definition := form.NewForm[rvSteppedModel](slicedriver.NewSliceDriver(&rows, nil)).
				FEID("stepped").
				Operation("edit").
				Schema(tc.schema)
			resolvable := form.NewFormResolvable("stepped/{id}", definition)
			mux := http.NewServeMux()
			form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
			initial := httptest.NewRequest(http.MethodGet, "/stepped/1/form", nil)
			initial.SetPathValue("id", "1")
			checkpoint, cookies := renderStatefulFormRequest(t, resolvable, initial)
			request := statefulFormRequest[rvSteppedModel](t, http.MethodPost, "/stepped/1/form/action?feid=stepped", checkpoint, cookies, "",
				url.Values{"Amount": {tc.value}}, []string{"Amount"}, nil)
			request.Header.Set("HX-Request", "true")
			request.Header.Set("HX-Current-URL", "/stepped/1/edit")
			response := httptest.NewRecorder()
			mux.ServeHTTP(response, request)
			t.Logf("Amount=%s: status %d, rows %+v", tc.value, response.Code, rows)
			if response.Code != http.StatusOK {
				t.Errorf("a value the browser offers was refused: status %d", response.Code)
			}
		})
	}
}
