package form_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"testing"

	"github.com/goiridium/iridium/bootstrap/batch"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/network/wrapper"
)

type zeroRecord struct {
	ID      uint
	Name    string
	Enabled bool
	Retries int
	Rate    float64
}

// A form that loads the record its route names, but sets no operation (a row
// action's modal form, say), runs as a create form. It dropped the record's
// zeros as "not filled in", so each field showed its DefaultValue instead and
// saving an edit to another field wrote those defaults over the stored zeros.
func TestARecordsZerosAreKeptWhateverTheOperation(t *testing.T) {
	for name, operation := range map[string]string{"no operation": "", "create": "create", "edit": "edit"} {
		t.Run(name, func(t *testing.T) {
			configureStatefulForms(t)
			batch.RegisterUserType[zeroRecord]()
			viewdefaults.RegisterDefaultViews()

			rows := []zeroRecord{{ID: 7, Name: "before"}}
			definition := form.New[zeroRecord](slicedriver.New(&rows, nil)).ID("zeros").Schema(
				fields.NewInput[zeroRecord]("Name"),
				fields.NewSwitch[zeroRecord]("Enabled").DefaultValue(true),
				fields.NewInput[zeroRecord]("Retries").Integer().DefaultValueAs(5),
				fields.NewInput[zeroRecord]("Rate").Float().DefaultValueAs(1.25),
			)
			if operation != "" {
				definition.Operation(operation)
			}
			resolvable := form.NewFormResolvable("rows/{id}", definition)
			mux := http.NewServeMux()
			form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))

			open := httptest.NewRequest(http.MethodGet, "/rows/7/form", nil)
			open.SetPathValue("id", "7")
			checkpoint, cookies := renderStatefulFormRequest(t, resolvable, open)
			shown := map[string][]string{}
			for _, field := range checkpoint.FieldsArr {
				shown[field.GetFormName()] = field.GetValue()
			}
			want := map[string][]string{"Name": {"before"}, "Enabled": {"false"}, "Retries": {"0"}, "Rate": {"0"}}
			if !reflect.DeepEqual(shown, want) {
				t.Errorf("the form shows %v, want the record's own values %v", shown, want)
			}

			request := statefulFormRequest[zeroRecord](t, http.MethodPost, "/rows/7/form/action?feid=zeros", checkpoint, cookies, "",
				url.Values{"Name": {"after"}}, []string{"Name"}, nil)
			response := httptest.NewRecorder()
			mux.ServeHTTP(response, request)
			if response.Code >= http.StatusBadRequest {
				t.Fatalf("the save was refused: status %d, body %q", response.Code, firstBodyLine(response.Body.String()))
			}
			if saved := (zeroRecord{ID: 7, Name: "after"}); len(rows) != 1 || rows[0] != saved {
				t.Fatalf("renaming the record stored %+v, want only its name changed: %+v", rows, saved)
			}
		})
	}
}
