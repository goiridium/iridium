package form_test

import (
	"net/http"
	"net/url"
	"reflect"
	"slices"
	"testing"

	"github.com/goiridium/iridium/bootstrap/batch"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/field/layout/repeater"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/network/wrapper"
)

type spacedModel struct {
	ID    uint
	Text  string
	Notes string
	Items []spacedItem
}

type spacedItem struct {
	Name string
}

func spacedForm(t *testing.T, rows *[]spacedModel, schema ...field.IFormFieldResolvable[spacedModel]) *http.ServeMux {
	t.Helper()
	configureStatefulForms(t)
	batch.RegisterUserType[spacedModel]()
	viewdefaults.RegisterDefaultViews()
	definition := form.New[spacedModel](slicedriver.New(rows, nil)).
		ID("spaced").
		Operation("edit").
		Schema(schema...)
	mux := http.NewServeMux()
	form.RegisterRoutes(form.NewFormResolvable("spaced/{id}", definition), wrapper.NewGeneralMux(mux))
	return mux
}

// A name pasted with the spaces around it was saved with them, and a unique
// check or an exact filter then missed it.
func TestATextInputIsSavedWithoutTheSpacesAroundIt(t *testing.T) {
	text := func() *fields.InputResolvable[spacedModel] { return fields.NewInput[spacedModel]("Text") }
	for name, tc := range map[string]struct {
		field   field.IFormFieldResolvable[spacedModel]
		stored  string
		posted  string
		want    string
		refused bool
	}{
		"a pasted name":                  {field: text(), stored: "old", posted: " \tAda  Lovelace\u00a0", want: "Ada  Lovelace"},
		"a stored value nobody touched":  {field: text(), stored: " old ", posted: " old ", want: " old "},
		"a stored value that was edited": {field: text(), stored: " old ", posted: " new ", want: "new"},
		"nothing but spaces":             {field: text(), stored: "old", posted: "   ", want: ""},
		"nothing but spaces, required":   {field: text().Required(), stored: "old", posted: "   ", want: "old", refused: true},
		"too short without them":         {field: text().MinLength(3), stored: "old", posted: " ab ", want: "old", refused: true},
		"short enough without them":      {field: text().MaxLength(3), stored: "old", posted: " abc ", want: "abc"},
		"KeepSpaces":                     {field: text().KeepSpaces(), stored: "old", posted: " new ", want: " new "},
		"KeepSpaces(false)":              {field: text().KeepSpaces(false), stored: "old", posted: " new ", want: "new"},
		"KeepSpacesFn":                   {field: text().KeepSpacesFn(func(*ctxform.Field[spacedModel]) (bool, error) { return true, nil }), stored: "old", posted: " new ", want: " new "},
		"a password":                     {field: text().Password(), stored: "old", posted: " new ", want: " new "},
		"a masked text":                  {field: text().VisualPassword(), stored: "old", posted: " new ", want: " new "},
		"a text area":                    {field: fields.NewTextArea[spacedModel]("Text"), stored: "old", posted: " new ", want: " new "},
	} {
		t.Run(name, func(t *testing.T) {
			rows := []spacedModel{{ID: 1, Text: tc.stored}}
			mux := spacedForm(t, &rows, tc.field)
			page, cookies := fillForm(t, mux, "/spaced/1/form")
			response := browserSubmit(t, mux, "/spaced/1/form/action?feid=spaced", "/spaced/1/edit", page, cookies, url.Values{"Text": {tc.posted}})
			wantCode := http.StatusOK
			if tc.refused {
				wantCode = http.StatusUnprocessableEntity
			}
			if response.Code != wantCode || rows[0].Text != tc.want {
				t.Fatalf("status %d, saved %q; want status %d, saved %q", response.Code, rows[0].Text, wantCode, tc.want)
			}
		})
	}
}

// The space between two words comes last for a moment. A live field sends it,
// and nothing changed yet.
func TestASpaceTypedAfterAWordIsNoLiveChange(t *testing.T) {
	var states []string
	rows := []spacedModel{{ID: 1, Text: "old"}}
	mux := spacedForm(t, &rows, fields.NewInput[spacedModel]("Text").Live().
		AfterStateUpdated(func(state string, _ *ctxform.Field[spacedModel]) (string, error) {
			states = append(states, state)
			return state, nil
		}))
	page, cookies := fillForm(t, mux, "/spaced/1/form")
	for _, typed := range []string{"Ada", "Ada ", "Ada  ", "Ada L"} {
		response := browserSubmit(t, mux, "/spaced/1/form/live?feid=spaced", "/spaced/1/edit", page, cookies, url.Values{"Text": {typed}})
		if response.Code != http.StatusOK {
			t.Fatalf("%q: status %d, body %q", typed, response.Code, firstBodyLine(response.Body.String()))
		}
		page = response.Body.String()
	}
	if want := []string{"Ada", "Ada L"}; !slices.Equal(states, want) {
		t.Fatalf("AfterStateUpdated saw %q, want %q", states, want)
	}
}

// The inputs of a repeater's rows are saved as the form's own are.
func TestARowsTextInputIsSavedWithoutTheSpacesAroundIt(t *testing.T) {
	rows := []spacedModel{{ID: 1, Items: []spacedItem{{Name: "one"}, {Name: " two "}}}}
	mux := spacedForm(t, &rows, repeater.NewRepeater[spacedModel]("Items").Schema(fields.NewInput[spacedModel]("Name")))
	page, cookies := fillForm(t, mux, "/spaced/1/form")
	response := browserSubmit(t, mux, "/spaced/1/form/action?feid=spaced", "/spaced/1/edit", page, cookies, url.Values{"Items[0].Name": {" first "}})
	if want := []spacedItem{{Name: "first"}, {Name: " two "}}; response.Code != http.StatusOK || !reflect.DeepEqual(rows[0].Items, want) {
		t.Fatalf("status %d, saved %+v; want %+v", response.Code, rows[0].Items, want)
	}
}
