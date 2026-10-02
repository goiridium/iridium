package formworkflows_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	viewdefaults "github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/field/layout"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type indexedNames struct {
	ID    uint
	Names []string
	Other string
}

// A fieldset may share the collection's name. Its retained base value must
// not be prepended to the indexed edits when the form is decoded.
func TestIndexedFieldsInsideSameNamedLayoutSaveTheirEdits(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[indexedNames]()
	viewdefaults.RegisterDefaultViews()
	rows := []indexedNames{{ID: 1, Names: []string{"old a", "old b"}, Other: "keep"}}
	def := form.NewForm[indexedNames](slicedriver.NewSliceDriver(&rows, nil)).FEID("names").Operation("edit").Schema(
		layout.NewFieldSetResolvable[indexedNames]("Names").Schema(
			components.NewInputResolvable[indexedNames, string]("Names[0]"),
			components.NewInputResolvable[indexedNames, string]("Names[1]"),
		),
	)
	resolved := form.NewFormResolvable("names/{id}", def)
	mux := http.NewServeMux()
	form.RegisterRoutes(resolved, wrapper.NewGeneralMux(mux))
	req := httptest.NewRequest("GET", "/names/1/form", nil)
	req.SetPathValue("id", "1")
	checkpoint, cookies := renderStatefulFormRequest(t, resolved, req)
	post := statefulFormRequest[indexedNames](t, "POST", "/names/1/form/action?feid=names", checkpoint, cookies, "", url.Values{"Names[0]": {"new a"}, "Names[1]": {"new b"}}, []string{"Names[0]", "Names[1]"}, nil)
	post.Header.Set("HX-Request", "true")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, post)
	if rec.Code != 200 || !reflect.DeepEqual(rows[0].Names, []string{"new a", "new b"}) || rows[0].Other != "keep" {
		t.Fatalf("save: status %d, record %+v", rec.Code, rows[0])
	}
}

type mirrorSettings struct {
	Names  []string
	Mirror []bool
}

func TestIndexedSwitchesKeepFalseValuesAndTheirPositions(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[mirrorSettings]()
	viewdefaults.RegisterDefaultViews()
	initial := mirrorSettings{Names: []string{"old a", "old b"}, Mirror: make([]bool, 16)}
	initial.Mirror[1] = true
	var saved *mirrorSettings
	var switches []field.IFormFieldResolvable[mirrorSettings]
	for i := range 16 {
		switches = append(switches, components.NewSwitchResolvable[mirrorSettings, bool](fmt.Sprintf("Mirror[%d]", i)).Checkbox())
	}
	def := form.NewForm[mirrorSettings](nil).FEID("mirrors").FillModel(func(*ctxForm.FormSubmit[mirrorSettings]) (*mirrorSettings, error) { return &initial, nil }).Schema(
		layout.NewFieldSetResolvable[mirrorSettings]("Names").Schema(components.NewInputResolvable[mirrorSettings, string]("Names[0]"), components.NewInputResolvable[mirrorSettings, string]("Names[1]")),
		layout.NewFieldSetResolvable[mirrorSettings]("Mirrors").Schema(switches...),
	).Action(func(ctx *ctxForm.FormSubmit[mirrorSettings]) error {
		var err error
		saved, err = ctx.FormModel()
		return err
	})
	resolved := form.NewFormResolvable("mirrors", def)
	mux := http.NewServeMux()
	form.RegisterRoutes(resolved, wrapper.NewGeneralMux(mux))
	checkpoint, cookies := renderStatefulFormRequest(t, resolved, httptest.NewRequest("GET", "/mirrors/form", nil))
	post := statefulFormRequest[mirrorSettings](t, "POST", "/mirrors/form/action?feid=mirrors", checkpoint, cookies, "", url.Values{"Names[0]": {"new a"}, "Names[1]": {"new b"}, "Mirror[0]": {"true"}, "Mirror[1]": {"false"}}, []string{"Names[0]", "Names[1]", "Mirror[0]", "Mirror[1]"}, nil)
	post.Header.Set("HX-Request", "true")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, post)
	want := mirrorSettings{Names: []string{"new a", "new b"}, Mirror: make([]bool, 16)}
	want.Mirror[0] = true
	if rec.Code != 200 || saved == nil || !reflect.DeepEqual(*saved, want) {
		t.Fatalf("indexed switch save: status %d, got %+v, want %+v", rec.Code, saved, want)
	}
}

// Hiding a middle control must not shift later edits into that position.
// Server changes to the hidden value remain authoritative after rendering.
func TestIndexedControlsPreserveHiddenAndUndeclaredPositions(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[indexedNames]()
	viewdefaults.RegisterDefaultViews()
	rows := []indexedNames{{ID: 1, Names: []string{"old a", "hidden", "old c", "undeclared"}, Other: "keep"}}
	def := form.NewForm[indexedNames](slicedriver.NewSliceDriver(&rows, nil)).FEID("positions").Operation("edit").Schema(
		layout.NewFieldSetResolvable[indexedNames]("Names").Schema(
			components.NewInputResolvable[indexedNames, string]("Names[0]"),
			components.NewInputResolvable[indexedNames, string]("Names[1]").Hidden(),
			components.NewInputResolvable[indexedNames, string]("Names[2]"),
		),
	)
	resolved := form.NewFormResolvable("positions/{id}", def)
	mux := http.NewServeMux()
	form.RegisterRoutes(resolved, wrapper.NewGeneralMux(mux))
	req := httptest.NewRequest("GET", "/positions/1/form", nil)
	req.SetPathValue("id", "1")
	checkpoint, cookies := renderStatefulFormRequest(t, resolved, req)
	rows[0].Names[1] = "server update"
	post := statefulFormRequest[indexedNames](t, "POST", "/positions/1/form/action?feid=positions", checkpoint, cookies, "", url.Values{"Names[0]": {"new a"}, "Names[2]": {"new c"}}, []string{"Names[0]", "Names[2]"}, nil)
	post.Header.Set("HX-Request", "true")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, post)
	want := []string{"new a", "server update", "new c", "undeclared"}
	if rec.Code != 200 || !reflect.DeepEqual(rows[0].Names, want) || rows[0].Other != "keep" {
		t.Fatalf("indexed positions: status %d, got %+v, want %+v", rec.Code, rows[0], want)
	}
}
