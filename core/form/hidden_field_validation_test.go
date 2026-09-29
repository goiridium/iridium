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
	"github.com/iridiumgo/iridium/core/field/layout"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/network/wrapper"
)

// saveLengthLimited renders an edit form over one stored lengthLimitedModel
// with the given schema, then saves it with values for the named controls.
func saveLengthLimited(t *testing.T, schema []field.IFormFieldResolvable[lengthLimitedModel], stored lengthLimitedModel, values url.Values, controls []string) (*httptest.ResponseRecorder, []lengthLimitedModel) {
	t.Helper()
	configureStatefulForms(t)
	batch.RegisterUserType[lengthLimitedModel]()
	viewdefaults.RegisterDefaultViews()
	stored.ID = 1
	rows := []lengthLimitedModel{stored}
	definition := form.NewForm[lengthLimitedModel](slicedriver.NewSliceDriver(&rows, nil)).
		FEID("consent").
		Operation("edit").
		Schema(schema...)
	resolvable := form.NewFormResolvable("consent/{id}", definition)
	mux := http.NewServeMux()
	form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
	initial := httptest.NewRequest(http.MethodGet, "/consent/1/form", nil)
	initial.SetPathValue("id", "1")
	checkpoint, cookies := renderStatefulFormRequest(t, resolvable, initial)

	request := statefulFormRequest[lengthLimitedModel](t, http.MethodPost, "/consent/1/form/action?feid=consent", checkpoint, cookies, "",
		values, controls, nil)
	request.Header.Set("HX-Request", "true")
	request.Header.Set("HX-Current-URL", "/consent/1/edit")
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	return response, rows
}

// A hidden field cannot be changed from the browser and is not saved, but
// its rules still ran on a save: a Required field hidden on edit, or one
// whose stored value breaks a rule tightened since, refused every save with
// no message on screen. Fields under a hidden or disabled layout were
// validated before the layout's state reached them.
func TestHiddenFieldsDoNotBlockTheSave(t *testing.T) {
	note := func() *components.InputResolvable[lengthLimitedModel, string] {
		return components.NewInputResolvable[lengthLimitedModel, string]("Note")
	}
	for name, tc := range map[string]struct {
		field      field.IFormFieldResolvable[lengthLimitedModel]
		storedNote string
	}{
		"a hidden Required field with no value":      {note().Hidden().Required(), ""},
		"a hidden field whose value breaks its rule": {note().Hidden().MinLength(8), "x"},
		"a field in a hidden fieldset":               {layout.NewFieldSetResolvable[lengthLimitedModel]("Extra").Hidden().Schema(note().MinLength(8)), "x"},
		"a field in a disabled fieldset":             {layout.NewFieldSetResolvable[lengthLimitedModel]("Extra").Disabled().Schema(note().MinLength(8)), "x"},
	} {
		t.Run(name, func(t *testing.T) {
			schema := []field.IFormFieldResolvable[lengthLimitedModel]{
				components.NewInputResolvable[lengthLimitedModel, string]("Code"),
				tc.field,
			}
			response, rows := saveLengthLimited(t, schema, lengthLimitedModel{Code: "A1", Note: tc.storedNote}, url.Values{"Code": {"B2"}}, []string{"Code"})
			if response.Code != http.StatusOK || rows[0].Code != "B2" || rows[0].Note != tc.storedNote {
				t.Fatalf("status %d, stored %+v; want 200 with Code B2 and Note %q kept", response.Code, rows[0], tc.storedNote)
			}
		})
	}

	t.Run("a visible field is still validated", func(t *testing.T) {
		schema := []field.IFormFieldResolvable[lengthLimitedModel]{
			components.NewInputResolvable[lengthLimitedModel, string]("Code").MinLength(3),
			note().Hidden(),
		}
		response, rows := saveLengthLimited(t, schema, lengthLimitedModel{Code: "A12"}, url.Values{"Code": {"B2"}}, []string{"Code"})
		if response.Code != http.StatusUnprocessableEntity {
			t.Fatalf("status %d, stored %+v; want 422", response.Code, rows[0])
		}
	})
}
