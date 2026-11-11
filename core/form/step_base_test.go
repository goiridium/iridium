package form_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/goiridium/iridium/bootstrap/batch"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/components"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/network/wrapper"
)

type steppedModel struct {
	ID     uint
	Level  float64
	Count  int
	Amount float64
}

// A browser counts a number or range input's steps from its min, but the
// server counted them from 0: with a minimum of 5 and a step of 10, every
// value the browser offers (5, 15, 25...) failed validation on save.
func TestStepsCountFromTheMinimum(t *testing.T) {
	for name, tc := range map[string]struct {
		schema   field.IFormFieldResolvable[steppedModel]
		control  string
		value    string
		accepted bool
	}{
		"range, a browser value": {
			schema:  components.NewRangeResolvable[steppedModel, float64]("Level").Min(5).Max(100).Step(10),
			control: "Level", value: "15", accepted: true,
		},
		"range, off the steps": {
			schema:  components.NewRangeResolvable[steppedModel, float64]("Level").Min(5).Max(100).Step(10),
			control: "Level", value: "20", accepted: false,
		},
		"number input, a browser value": {
			schema:  components.NewInputResolvable[steppedModel, int]("Count").Number().MinValue(5).NumericStep(10),
			control: "Count", value: "25", accepted: true,
		},
		"number input, off the steps": {
			schema:  components.NewInputResolvable[steppedModel, int]("Count").Number().MinValue(5).NumericStep(10),
			control: "Count", value: "30", accepted: false,
		},
		// The browser's steps carry the minimum's decimals as well as the
		// step's, so the decimals rule allows both.
		"number input, a minimum with more decimals than the step": {
			schema:  components.NewInputResolvable[steppedModel, float64]("Amount").Number().MinValue(0.5).NumericStep(1),
			control: "Amount", value: "1.5", accepted: true,
		},
		"number input, a minimum with decimals, off the steps": {
			schema:  components.NewInputResolvable[steppedModel, float64]("Amount").Number().MinValue(0.5).NumericStep(1),
			control: "Amount", value: "1.25", accepted: false,
		},
		"number input, decimal step from a decimal minimum": {
			schema:  components.NewInputResolvable[steppedModel, float64]("Amount").Number().MinValue(0.25).NumericStep(0.5),
			control: "Amount", value: "0.75", accepted: true,
		},
		"number input without a minimum counts from 0": {
			schema:  components.NewInputResolvable[steppedModel, int]("Count").Number().NumericStep(10),
			control: "Count", value: "30", accepted: true,
		},
		// The default step is 0.01; dividing floats refused about one amount
		// in 25 in the millions.
		"number input with the default step, an amount in the millions": {
			schema:  components.NewInputResolvable[steppedModel, float64]("Amount").Number(),
			control: "Amount", value: "1234567.89", accepted: true,
		},
		"number input with the default step, off the steps": {
			schema:  components.NewInputResolvable[steppedModel, float64]("Amount").Number(),
			control: "Amount", value: "1234567.895", accepted: false,
		},
	} {
		t.Run(name, func(t *testing.T) {
			configureStatefulForms(t)
			batch.RegisterUserType[steppedModel]()
			viewdefaults.RegisterDefaultViews()
			rows := []steppedModel{{ID: 1, Level: 5, Count: 5}}
			definition := form.NewForm[steppedModel](slicedriver.NewSliceDriver(&rows, nil)).
				FEID("stepped").
				Operation("edit").
				Schema(tc.schema)
			resolvable := form.NewFormResolvable("stepped/{id}", definition)
			mux := http.NewServeMux()
			form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
			initial := httptest.NewRequest(http.MethodGet, "/stepped/1/form", nil)
			initial.SetPathValue("id", "1")
			checkpoint, cookies := renderStatefulFormRequest(t, resolvable, initial)

			request := statefulFormRequest[steppedModel](t, http.MethodPost, "/stepped/1/form/action?feid=stepped", checkpoint, cookies, "",
				url.Values{tc.control: {tc.value}}, []string{tc.control}, nil)
			request.Header.Set("HX-Request", "true")
			request.Header.Set("HX-Current-URL", "/stepped/1/edit")
			response := httptest.NewRecorder()
			mux.ServeHTTP(response, request)

			want := http.StatusUnprocessableEntity
			if tc.accepted {
				want = http.StatusOK
			}
			if response.Code != want {
				t.Fatalf("%s=%s: status %d, rows %+v; want %d", tc.control, tc.value, response.Code, rows, want)
			}
		})
	}
}
