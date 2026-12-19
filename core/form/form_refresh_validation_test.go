package form_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/goiridium/iridium/bootstrap/batch"
	"github.com/goiridium/iridium/bootstrap/resolvers"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/rules"
	"github.com/goiridium/iridium/internal/registry"
)

type refreshedNote struct {
	ID    uint
	Title string
	Body  string
}

// A page refreshes its forms when it catches up: a tab shown again, or its
// event stream back after a drop. The refresh ignored validation, so the
// errors a refused save had shown were gone while the value that failed
// stayed, though a live update for another field keeps them.
func TestARefreshedFormKeepsTheErrorsOfTheFieldsTouched(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[refreshedNote]()
	viewdefaults.RegisterDefaultViews()
	notes := []refreshedNote{{ID: 1, Title: "Minutes", Body: "Kept"}}
	resolvable := form.NewFormResolvable("notes/{id}", form.New[refreshedNote](slicedriver.New(&notes, nil)).ID("note").Operation("edit").Schema(
		fields.NewInput[refreshedNote]("Title").Rules(rules.NotIn([]string{"Untitled"})),
		fields.NewInput[refreshedNote]("Body").Rules(rules.NotIn([]string{"Draft"})),
	))
	open := httptest.NewRequest(http.MethodGet, "/notes/1/form", nil)
	open.SetPathValue("id", "1")
	checkpoint, cookies := renderStatefulFormRequest(t, resolvable, open)

	// The page refreshes with the value its save was refused for, in a field
	// the user typed in; Body fails too, but nobody touched it.
	refresh := statefulFormRequest[refreshedNote](t, http.MethodPost, "/notes/1/form?feid=note", checkpoint, cookies, "",
		url.Values{"Title": {"Untitled"}}, []string{"Title"}, nil)
	refresh.SetPathValue("id", "1")
	refresh.Header.Set("HX-Request", "true")
	recorder := httptest.NewRecorder()
	refreshed, err := registry.ResolveConcreteWithRequest[*form.FormResolvable[refreshedNote], *form.FormConcrete, *ctxform.FormSubmit[refreshedNote]](
		recorder, refresh, resolvers.FormResolverRefresh, resolvable)
	if err != nil {
		t.Fatalf("refresh: %v", err)
	}
	messages := map[string][]string{}
	for _, f := range refreshed.FieldsArr {
		messages[f.GetFormName()] = f.GetValidationMessages()
	}
	if len(messages["Title"]) == 0 {
		t.Errorf("the refreshed form shows no error for Title, which the user touched")
	}
	if len(messages["Body"]) != 0 {
		t.Errorf("the refreshed form shows %v for Body, which nobody touched", messages["Body"])
	}
	if recorder.Code != http.StatusUnprocessableEntity || recorder.Header().Get("X-Iridium-Validation") != "true" {
		t.Errorf("the refresh answered %d with X-Iridium-Validation %q, want a validation answer", recorder.Code, recorder.Header().Get("X-Iridium-Validation"))
	}
}
