package form_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	viewdefaults "github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type typedValuesModel struct {
	ID    uint
	Level int8
	Count int
}

// A value that does not fit its field's Go type ("abc" or "12.5" for an int,
// 300 for an int8) passed validation (a text input only checks its length)
// and then failed when the model was built or when a typed hook read it, so
// the user got a 500 with no message and lost their input. It is now a
// validation error on that field, and nothing is saved.
func TestValuesThatDoNotFitTheFieldTypeAreValidationErrors(t *testing.T) {
	for name, tc := range map[string]struct {
		hook         bool
		field, value string
		live         bool
	}{
		"int8 300 with a typed hook":          {hook: true, field: "Level", value: "300"},
		"int abc with a typed hook":           {hook: true, field: "Count", value: "abc"},
		"int abc":                             {field: "Count", value: "abc"},
		"int8 300":                            {field: "Level", value: "300"},
		"int 12.5":                            {field: "Count", value: "12.5"},
		"int 1e3":                             {field: "Count", value: "1e3"},
		"int 99999999999999999999":            {field: "Count", value: "99999999999999999999"},
		"live int abc with a typed live hook": {hook: true, field: "Count", value: "abc", live: true},
	} {
		t.Run(name, func(t *testing.T) {
			configureStatefulForms(t)
			batch.RegisterUserType[typedValuesModel]()
			viewdefaults.RegisterDefaultViews()
			rows := []typedValuesModel{{ID: 1, Level: 5, Count: 7}}
			level := components.NewInputResolvable[typedValuesModel, int8]("Level")
			count := components.NewInputResolvable[typedValuesModel, int]("Count")
			if tc.hook {
				level.MutateStateBeforeValidate(func(s int8, _ *ctxForm.Field[typedValuesModel]) (int8, error) { return s, nil })
				count.MutateStateBeforeValidate(func(s int, _ *ctxForm.Field[typedValuesModel]) (int, error) { return s, nil })
			}
			if tc.live {
				count.Live().AfterStateUpdated(func(s int, _ *ctxForm.Field[typedValuesModel]) (int, error) { return s, nil })
			}
			definition := form.NewForm[typedValuesModel](slicedriver.NewSliceDriver(&rows, nil)).
				FEID("typed-values").
				Operation("edit").
				Schema(level, count)
			resolvable := form.NewFormResolvable("typed-values/{id}", definition)
			mux := http.NewServeMux()
			form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
			initial := httptest.NewRequest(http.MethodGet, "/typed-values/1/form", nil)
			initial.SetPathValue("id", "1")
			checkpoint, cookies := renderStatefulFormRequest(t, resolvable, initial)

			route := "/typed-values/1/form/action?feid=typed-values"
			if tc.live {
				route = "/typed-values/1/form/live?feid=typed-values"
			}
			request := statefulFormRequest[typedValuesModel](t, http.MethodPost, route, checkpoint, cookies, "",
				url.Values{tc.field: {tc.value}}, []string{tc.field}, nil)
			request.Header.Set("HX-Request", "true")
			request.Header.Set("HX-Current-URL", "/typed-values/1/edit")
			if tc.live {
				request.Header.Set("X-Iridium-Field", tc.field)
			}
			response := httptest.NewRecorder()
			mux.ServeHTTP(response, request)

			if rows[0] != (typedValuesModel{ID: 1, Level: 5, Count: 7}) {
				t.Fatalf("the record changed: %+v", rows[0])
			}
			if response.Code != http.StatusUnprocessableEntity || response.Header().Get("X-Iridium-Validation") != "true" {
				t.Fatalf("status %d, body %q; want a validation failure", response.Code, firstBodyLine(response.Body.String()))
			}
			if !strings.Contains(response.Body.String(), "Please enter a valid value") {
				t.Fatalf("the field shows no message: %q", response.Body.String())
			}
		})
	}
}
