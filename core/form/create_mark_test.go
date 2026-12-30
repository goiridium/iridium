package form_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/goiridium/iridium/bootstrap/batch"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
)

// A create form that stays on its page after a save comes back as a fresh
// form for the next record, and the browser starts its layouts over: a wizard
// returns to its first step. An edit form reloaded after its save shows the
// record it saved, and its wizard stays on its step. The browser tells them
// apart by the mark on a create form's draft.
func TestAFormMarksTheDraftOfACreateForm(t *testing.T) {
	type definition = *form.FormDefinitionResolvable[routeComment]
	fill := func(ctx *ctxform.FormSubmit[routeComment]) (*routeComment, error) {
		return &routeComment{ID: 7, Text: "the only one"}, nil
	}
	for name, test := range map[string]struct {
		route     string
		configure func(definition) definition
		creates   bool
	}{
		"a create form": {"comments/create", func(d definition) definition { return d.Operation("create") }, true},
		// With no operation, a form on a route without a record creates one.
		"a form with no operation": {"comments/create", func(d definition) definition { return d }, true},
		// The route names the post the comment is for.
		"a create form on a record's route":            {"posts/{id}", func(d definition) definition { return d.Operation("create") }, true},
		"an edit form":                                 {"comments/{id}", func(d definition) definition { return d.Operation("edit") }, false},
		"a form with no operation on a record's route": {"comments/{id}", func(d definition) definition { return d }, false},
		// A record with no route of its own, such as the app's settings.
		"an edit form filled by FillModel": {"settings", func(d definition) definition { return d.Operation("edit").FillModel(fill) }, false},
	} {
		t.Run(name, func(t *testing.T) {
			configureStatefulForms(t)
			batch.RegisterUserType[routeComment]()
			viewdefaults.RegisterDefaultViews()

			rows := []routeComment{{ID: 7, PostID: "1", Text: "the only one"}}
			resolvable := form.NewFormResolvable(test.route, test.configure(form.New[routeComment](slicedriver.New(&rows, nil)).Schema(
				fields.NewInput[routeComment]("Text"),
			)))
			path := "/" + strings.Replace(test.route, "{id}", "7", 1) + "/form"
			open := httptest.NewRequest(http.MethodGet, path, nil)
			if strings.Contains(test.route, "{id}") {
				open.SetPathValue("id", "7")
			}
			checkpoint, _ := renderStatefulFormRequest(t, resolvable, open)
			if checkpoint.StateCreatesBool != test.creates {
				t.Errorf("the form's draft is marked as creating a record: %t, want %t", checkpoint.StateCreatesBool, test.creates)
			}
		})
	}
}
