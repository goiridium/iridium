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
	"github.com/goiridium/iridium/internal/registry"
)

// A form that stays after a save renders the fields it resolved again once
// the save changed the record. Their spans were not bound to the form's
// grid, so a full-width field in a three-column form took one column, and
// the fields after it moved up beside it.
func TestRerenderedFormKeepsAFullWidthFieldAfterASave(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[TestForm]()
	viewdefaults.RegisterDefaultViews()

	rows := []TestForm{{Id: 1, Name: "Ada", Age: 36}}
	definition := form.New[TestForm](slicedriver.New(&rows, nil)).
		ID("span").
		Operation("edit").
		SchemaColumnsFixed(3).
		Schema(fields.NewInput[TestForm]("Name").ColumnSpanFull(), fields.NewInput[TestForm]("Age")).
		Action(func(ctx *ctxform.FormSubmit[TestForm]) error {
			_, err := ctx.Save()
			return err
		}).
		RerenderAfterSubmit()
	resolvable := form.NewFormResolvable("span/{id}", definition)
	initial := httptest.NewRequest(http.MethodGet, "/span/1/form", nil)
	initial.SetPathValue("id", "1")
	checkpoint, cookies := renderStatefulFormRequest(t, resolvable, initial)
	if span := checkpoint.FieldsArr[0].GetColumnSpan()["lg"]; span != 3 {
		t.Fatalf("the form's own render gives the full-width field %d columns, want 3", span)
	}

	request := statefulFormRequest[TestForm](t, http.MethodPost, "/span/1/form/action?feid=span", checkpoint, cookies, "",
		url.Values{"Name": {"Grace"}, "Age": {"36"}}, []string{"Name"}, nil)
	request.SetPathValue("id", "1")
	request.Header.Set("HX-Request", "true")
	request.Header.Set("HX-Current-URL", "/span/1/edit")
	recorder := httptest.NewRecorder()
	concrete, err := registry.ResolveConcreteWithRequest[*form.FormResolvable[TestForm], *form.FormConcrete, *ctxform.FormSubmit[TestForm]](
		recorder, request, resolvers.FormResolverAction, resolvable,
	)
	if err != nil {
		t.Fatal(err)
	}
	if rows[0].Name != "Grace" || len(concrete.FieldsArr) != 2 {
		t.Fatalf("status %d, stored %+v, %d fields; want the save to go through and both fields rendered", recorder.Code, rows[0], len(concrete.FieldsArr))
	}
	for breakpoint, span := range concrete.FieldsArr[0].GetColumnSpan() {
		if span != 3 {
			t.Errorf("after the save, the full-width field spans %d columns at %s, want 3", span, breakpoint)
		}
	}
	if span := concrete.FieldsArr[0].GetColumnSpan()["lg"]; span != 3 {
		t.Errorf("after the save, the full-width field spans %d columns at lg, want 3", span)
	}
	if span := concrete.FieldsArr[1].GetColumnSpan()["lg"]; span != 1 {
		t.Errorf("after the save, the next field spans %d columns at lg, want 1", span)
	}
}
