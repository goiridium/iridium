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
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type lengthLimitedModel struct {
	ID   uint
	Code string
	Note string
}

// A value of only spaces is not empty: the length rules used to skip it, so
// an optional field stored any number of spaces past its maximum.
func TestLengthRulesRefuseLongWhitespaceValues(t *testing.T) {
	for name, tc := range map[string]struct {
		schema   field.IFormFieldResolvable[lengthLimitedModel]
		control  string
		value    string
		accepted bool
	}{
		"text input with MaxLength(5), 50 spaces": {
			schema:  components.NewInputResolvable[lengthLimitedModel, string]("Code").MaxLength(5),
			control: "Code", value: strings.Repeat(" ", 50), accepted: false,
		},
		"text input's default length limit, 150 spaces": {
			schema:  components.NewInputResolvable[lengthLimitedModel, string]("Code"),
			control: "Code", value: strings.Repeat(" ", 150), accepted: false,
		},
		"textarea with MaxLength(10), 50 line breaks": {
			schema:  components.NewTextAreaResolvable[lengthLimitedModel, string]("Note").MaxLength(10),
			control: "Note", value: strings.Repeat("\n", 50), accepted: false,
		},
		"optional text input with MinLength(3), left empty": {
			schema:  components.NewInputResolvable[lengthLimitedModel, string]("Code").MinLength(3),
			control: "Code", value: "", accepted: true,
		},
		"text input with MaxLength(5), five spaces": {
			schema:  components.NewInputResolvable[lengthLimitedModel, string]("Code").MaxLength(5),
			control: "Code", value: "     ", accepted: true,
		},
	} {
		t.Run(name, func(t *testing.T) {
			configureStatefulForms(t)
			batch.RegisterUserType[lengthLimitedModel]()
			viewdefaults.RegisterDefaultViews()
			rows := []lengthLimitedModel{{ID: 1, Code: "A1"}}
			definition := form.NewForm[lengthLimitedModel](slicedriver.NewSliceDriver(&rows, nil)).
				FEID("limited").
				Operation("edit").
				Schema(tc.schema)
			resolvable := form.NewFormResolvable("limited/{id}", definition)
			mux := http.NewServeMux()
			form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
			initial := httptest.NewRequest(http.MethodGet, "/limited/1/form", nil)
			initial.SetPathValue("id", "1")
			checkpoint, cookies := renderStatefulFormRequest(t, resolvable, initial)

			request := statefulFormRequest[lengthLimitedModel](t, http.MethodPost, "/limited/1/form/action?feid=limited", checkpoint, cookies, "",
				url.Values{tc.control: {tc.value}}, []string{tc.control}, nil)
			request.Header.Set("HX-Request", "true")
			request.Header.Set("HX-Current-URL", "/limited/1/edit")
			response := httptest.NewRecorder()
			mux.ServeHTTP(response, request)

			want := http.StatusUnprocessableEntity
			if tc.accepted {
				want = http.StatusOK
			}
			if response.Code != want {
				t.Fatalf("%s=%q: status %d, stored %+v; want %d", tc.control, tc.value, response.Code, rows[0], want)
			}
		})
	}
}
