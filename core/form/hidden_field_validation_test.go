package form_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync/atomic"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	viewdefaults "github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/field/layout"
	"github.com/iridiumgo/iridium/core/field/layout/repeater"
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

type hiddenRowItem struct {
	ID   uint
	Code string
}

type hiddenRowsModel struct {
	ID    uint
	Name  string
	Items []hiddenRowItem
}

// A save rebuilds repeater rows whole from the draft, hidden fields included,
// and the draft keeps a value refused while its field was shown. A hidden row
// field's rules are therefore still what keeps that value out: typing a value
// the rules refuse, then changing whatever hides the field, must not save it.
func TestHiddenRepeaterRowFieldKeepsItsRules(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[hiddenRowsModel]()
	viewdefaults.RegisterDefaultViews()
	var hide atomic.Bool
	rows := []hiddenRowsModel{{ID: 1, Name: "n", Items: []hiddenRowItem{{ID: 11, Code: "ok"}}}}
	definition := form.NewForm[hiddenRowsModel](slicedriver.NewSliceDriver(&rows, nil)).
		FEID("hidden-row").
		Operation("edit").
		RerenderAfterSubmit().
		Schema(
			components.NewInputResolvable[hiddenRowsModel, string]("Name"),
			repeater.NewRepeaterResolvable[hiddenRowsModel]("Items").Schema(
				components.NewInputResolvable[hiddenRowsModel, string]("Code").
					MaxLength(3).
					HiddenFn(func(*ctxForm.Field[hiddenRowsModel]) bool { return hide.Load() }),
			),
		)
	resolvable := form.NewFormResolvable("hidden-row/{id}", definition)
	initial := httptest.NewRequest(http.MethodGet, "/hidden-row/1/form", nil)
	initial.SetPathValue("id", "1")
	checkpoint, cookies := renderStatefulFormRequest(t, resolvable, initial)

	send := func(resolver, route string, from *form.FormConcrete, values url.Values, touched []string, header map[string]string) (*form.FormConcrete, int) {
		request := statefulFormRequest[hiddenRowsModel](t, http.MethodPost, route, from, cookies, "", values, touched, nil)
		request.SetPathValue("id", "1")
		request.Header.Set("HX-Request", "true")
		request.Header.Set("HX-Current-URL", "/hidden-row/1/edit")
		for name, value := range header {
			request.Header.Set(name, value)
		}
		recorder := httptest.NewRecorder()
		concrete, _ := bootstrap.ResolveConcreteWithRequest[*form.FormResolvable[hiddenRowsModel], *form.FormConcrete, *ctxForm.FormSubmit[hiddenRowsModel]](
			recorder, request, resolver, resolvable,
		)
		cookies = keepCookies(cookies, recorder)
		return concrete, recorder.Code
	}

	// Shown, the too-long code is refused, and the draft keeps it.
	refused, status := send(resolvers.FormResolverAction, "/hidden-row/1/form/action?feid=hidden-row", checkpoint,
		url.Values{"Name": {"n"}, "Items[0].Code": {"TOOLONG"}}, []string{"Items[0].Code"}, nil)
	if refused == nil || refused.StateTokenStr == "" || rows[0].Items[0].Code != "ok" {
		t.Fatalf("submitting TOOLONG while shown: status %d, stored %+v; want it refused", status, rows[0].Items)
	}

	// A live change of Name re-renders the form with Code hidden, as a
	// HiddenFn reading another field would.
	hide.Store(true)
	live, status := send(resolvers.FormResolverLive, "/hidden-row/1/form/live?feid=hidden-row", refused,
		url.Values{"Name": {"n2"}, "Items[0].Code": {"TOOLONG"}}, []string{"Name"}, map[string]string{"X-Iridium-Field": "Name"})
	if live == nil || live.StateTokenStr == "" {
		t.Fatalf("live change with Code hidden: status %d, no form to continue from", status)
	}

	_, status = send(resolvers.FormResolverAction, "/hidden-row/1/form/action?feid=hidden-row", live,
		url.Values{"Name": {"n2"}}, []string{"Name"}, nil)
	if len(rows[0].Items) > 0 && rows[0].Items[0].Code == "TOOLONG" {
		t.Fatalf("status %d, stored %+v: the hidden row field's refused value was saved", status, rows[0])
	}
}
