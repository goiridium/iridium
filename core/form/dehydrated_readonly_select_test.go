package form_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"testing"

	"github.com/goiridium/iridium/bootstrap/batch"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxForm"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field/components"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/network/wrapper"
)

// A read-only field skipped its rules, but a Dehydrated one still wrote its
// draft value into the model, so a select that turned read-only saved a key
// that was no longer among its options. A field whose value is saved now
// runs its rules even while read-only.
func TestReadOnlyDehydratedSelectRefusesAKeyOutsideItsOptions(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[nativeCountryModel]()
	viewdefaults.RegisterDefaultViews()

	locked := false
	options := []collections.Pair[string, string]{{Key: "ca", Value: "Canada"}, {Key: "fr", Value: "France"}}
	rows := []nativeCountryModel{{ID: 1, Name: "old", Country: "ca"}}
	definition := form.NewForm[nativeCountryModel](slicedriver.NewSliceDriver(&rows, nil)).FEID("country").Operation("edit").Schema(
		components.NewInputResolvable[nativeCountryModel, string]("Name"),
		components.NewSelectResolvable[nativeCountryModel, string]("Country").
			OptionsFn(func(*ctxForm.Field[nativeCountryModel]) []collections.Pair[string, string] { return options }).
			ReadOnlyFn(func(*ctxForm.Field[nativeCountryModel]) bool { return locked }).
			Dehydrated(),
	)
	resolvable := form.NewFormResolvable("country/{id}", definition).Action(func(ctx *ctxForm.FormSubmit[nativeCountryModel]) error {
		_, err := ctx.Save()
		return err
	})
	mux := http.NewServeMux()
	form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))

	initial := httptest.NewRequest(http.MethodGet, "/country/1/form", nil)
	initial.SetPathValue("id", "1")
	checkpoint, cookies := renderStatefulFormRequest(t, resolvable, initial)

	// While the select is editable and offers France, the draft takes it.
	refresh := statefulFormRequest[nativeCountryModel](t, http.MethodPost, "/country/1/form?feid=country", checkpoint, cookies, "",
		url.Values{"Country": {"fr"}}, []string{"Country"}, nil)
	refresh.Header.Set("HX-Request", "true")
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, refresh)
	token := regexp.MustCompile(`name="_iridium_state" value="([^"]+)"`).FindStringSubmatch(response.Body.String())
	if response.Code != http.StatusOK || token == nil {
		t.Fatalf("refresh: status %d %q", response.Code, firstBodyLine(response.Body.String()))
	}
	checkpoint.StateTokenStr = token[1]

	// By the save, France is no longer offered and the select is read-only.
	options = options[:1]
	locked = true
	save := statefulFormRequest[nativeCountryModel](t, http.MethodPost, "/country/1/form/action?feid=country", checkpoint, cookies, "",
		url.Values{"Country": {"fr"}, "Name": {"new"}}, []string{"Name"}, nil)
	save.Header.Set("HX-Request", "true")
	save.Header.Set("HX-Current-URL", "/country/1/edit")
	response = httptest.NewRecorder()
	mux.ServeHTTP(response, save)
	if response.Code != http.StatusUnprocessableEntity || rows[0].Country != "ca" {
		t.Fatalf("save: status %d, country %q; want a validation failure and the stored ca", response.Code, rows[0].Country)
	}
}
