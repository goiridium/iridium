package form_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"testing"

	"github.com/goiridium/iridium/bootstrap/batch"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/context/ctxForm"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field/components"
	"github.com/goiridium/iridium/core/field/layout/repeater"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/network/wrapper"
)

// A repeater row field locked when the form is saved (here read-only) still
// saved the value the draft took while it was editable: every draft value
// under a repeater went into the model, and each stored row kept only the
// fields the repeater doesn't declare. A locked row field now keeps its
// stored row's value, as a locked field outside a repeater does.
func TestLockedRepeaterRowFieldKeepsItsStoredValueOnSave(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[repCountModel]()
	viewdefaults.RegisterDefaultViews()

	locked := false
	rows := []repCountModel{{ID: 1, Title: "t", Lines: []repCountLine{{Text: "stored"}}}}
	definition := form.NewForm[repCountModel](slicedriver.NewSliceDriver(&rows, nil)).FEID("rc").Operation("edit").Schema(
		components.NewInputResolvable[repCountModel, string]("Title"),
		repeater.NewRepeaterResolvable[repCountModel]("Lines").Schema(
			components.NewInputResolvable[repCountModel, string]("Text").
				ReadOnlyFn(func(*ctxForm.Field[repCountModel]) bool { return locked }),
		),
	)
	resolvable := form.NewFormResolvable("rc/{id}", definition).Action(func(ctx *ctxForm.FormSubmit[repCountModel]) error {
		_, err := ctx.Save()
		return err
	})
	mux := http.NewServeMux()
	form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))

	initial := httptest.NewRequest(http.MethodGet, "/rc/1/form", nil)
	initial.SetPathValue("id", "1")
	checkpoint, cookies := renderStatefulFormRequest(t, resolvable, initial)

	// While the field is editable, a live refresh puts a new value in the
	// draft.
	refresh := statefulFormRequest[repCountModel](t, http.MethodPost, "/rc/1/form?feid=rc", checkpoint, cookies, "",
		url.Values{"Lines[0].Text": {"changed"}}, []string{"Lines[0].Text"}, nil)
	refresh.Header.Set("HX-Request", "true")
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, refresh)
	token := regexp.MustCompile(`name="_iridium_state" value="([^"]+)"`).FindStringSubmatch(response.Body.String())
	if response.Code != http.StatusOK || token == nil {
		t.Fatalf("refresh: status %d %q", response.Code, firstBodyLine(response.Body.String()))
	}
	checkpoint.StateTokenStr = token[1]

	// The field is locked by the time the form is saved.
	locked = true
	save := statefulFormRequest[repCountModel](t, http.MethodPost, "/rc/1/form/action?feid=rc", checkpoint, cookies, "",
		url.Values{"Lines[0].Text": {"changed"}}, []string{"Title"}, nil)
	save.Header.Set("HX-Request", "true")
	save.Header.Set("HX-Current-URL", "/rc/1/edit")
	response = httptest.NewRecorder()
	mux.ServeHTTP(response, save)
	if response.Code != http.StatusOK {
		t.Fatalf("save: status %d %q", response.Code, firstBodyLine(response.Body.String()))
	}
	if got := rows[0].Lines[0].Text; got != "stored" {
		t.Fatalf("the row field, read-only when saved, saved %q; want its stored value", got)
	}
}
