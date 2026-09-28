package form_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	viewdefaults "github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/field/layout/repeater"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/formstate"
)

// newShownKeyForm is an edit form whose repeater shows each row's ID next to
// its Note.
func newShownKeyForm(t *testing.T) (*[]keptRowsModel, *form.FormResolvable[keptRowsModel]) {
	t.Helper()
	configureStatefulForms(t)
	batch.RegisterUserType[keptRowsModel]()
	viewdefaults.RegisterDefaultViews()
	rows := []keptRowsModel{{ID: 1, Name: "old", Items: []keptRow{storedRow(11, "a", "s1"), storedRow(12, "b", "s2")}}}
	definition := form.NewForm[keptRowsModel](slicedriver.NewSliceDriver(&rows, nil)).
		FEID("shown-key").
		Operation("edit").
		RerenderAfterSubmit().
		Schema(
			components.NewInputResolvable[keptRowsModel, string]("Name"),
			repeater.NewRepeaterResolvable[keptRowsModel]("Items").
				Schema(
					components.NewInputResolvable[keptRowsModel, uint]("ID"),
					components.NewInputResolvable[keptRowsModel, string]("Note"),
				),
		)
	return &rows, form.NewFormResolvable("shown-key/{id}", definition)
}

// rowKeyInputs returns the repeater's row ID inputs by form name.
func rowKeyInputs(checkpoint *form.FormConcrete) map[string]field.IField {
	inputs := map[string]field.IField{}
	var walk func([]field.IField)
	walk = func(fields []field.IField) {
		for _, f := range fields {
			if f == nil {
				continue
			}
			if name := f.GetFormName(); strings.HasPrefix(name, "Items[") && strings.HasSuffix(name, "].ID") {
				inputs[name] = f
			}
			if layout, ok := f.(interface{ GetFields() []field.IField }); ok {
				walk(layout.GetFields())
			}
		}
	}
	walk(checkpoint.FieldsArr)
	return inputs
}

// A repeater that shows its rows' keys must not let a submission give a row
// loaded from the record another key: saved by key, that row would be written
// over another one. The key input of a stored row is read-only and the stored
// key is kept; a row added in the draft still takes the key typed into it.
func TestRepeaterKeepsTheKeysOfItsStoredRows(t *testing.T) {
	t.Run("stored rows show their key read-only, new rows editable", func(t *testing.T) {
		_, resolvable := newShownKeyForm(t)
		request := httptest.NewRequest(http.MethodGet, "/shown-key/1/form", nil)
		request.SetPathValue("id", "1")
		checkpoint, cookies := renderStatefulFormRequest(t, resolvable, request)
		inputs := rowKeyInputs(checkpoint)
		for _, name := range []string{"Items[0].ID", "Items[1].ID"} {
			if input, ok := inputs[name]; !ok || !input.IsReadOnly() {
				t.Errorf("%s of a stored row is editable (found %v)", name, ok)
			}
		}

		meta, err := json.Marshal(formstate.SubmissionMeta{
			Version:  formstate.SubmissionMetaProtocolVersion,
			Commands: []formstate.StructuralCommand{{Type: formstate.StructuralCommandAdd, Path: "Items"}},
		})
		if err != nil {
			t.Fatal(err)
		}
		live := statefulFormRequest[keptRowsModel](t, http.MethodPost, "/shown-key/1/form/live?feid=shown-key", checkpoint, cookies, "",
			url.Values{"Items[0].ID": {"11"}, "Items[0].Note": {"a"}, "Items[1].ID": {"12"}, "Items[1].Note": {"b"}}, nil,
			url.Values{form.MetaFieldName: {string(meta)}})
		live.SetPathValue("id", "1")
		live.Header.Set("X-Iridium-Field", "Items")
		added, err := bootstrap.ResolveConcreteWithRequest[*form.FormResolvable[keptRowsModel], *form.FormConcrete, *ctxForm.FormSubmit[keptRowsModel]](
			httptest.NewRecorder(), live, resolvers.FormResolverLive, resolvable,
		)
		if err != nil {
			t.Fatal(err)
		}
		inputs = rowKeyInputs(added)
		if input, ok := inputs["Items[2].ID"]; !ok || input.IsReadOnly() {
			t.Errorf("the key of a row added in the draft is not editable (found %v)", ok)
		}
		if input, ok := inputs["Items[0].ID"]; !ok || !input.IsReadOnly() {
			t.Error("a stored row's key became editable after a row was added")
		}
	})

	t.Run("a submission giving a stored row another row's key", func(t *testing.T) {
		rows, resolvable := newShownKeyForm(t)
		request := httptest.NewRequest(http.MethodGet, "/shown-key/1/form", nil)
		request.SetPathValue("id", "1")
		checkpoint, cookies := renderStatefulFormRequest(t, resolvable, request)

		forged := statefulFormRequest[keptRowsModel](t, http.MethodPost, "/shown-key/1/form/action?feid=shown-key", checkpoint, cookies, "",
			url.Values{"Name": {"new"}, "Items[0].ID": {"12"}, "Items[0].Note": {"forged"}, "Items[1].ID": {"12"}, "Items[1].Note": {"b"}}, nil, nil)
		forged.SetPathValue("id", "1")
		forged.Header.Set("HX-Request", "true")
		forged.Header.Set("HX-Current-URL", "/shown-key/1/edit")
		_, _ = bootstrap.ResolveConcreteWithRequest[*form.FormResolvable[keptRowsModel], *form.FormConcrete, *ctxForm.FormSubmit[keptRowsModel]](
			httptest.NewRecorder(), forged, resolvers.FormResolverAction, resolvable,
		)

		items := (*rows)[0].Items
		if len(items) != 2 || items[0].ID != 11 || items[1].ID != 12 || items[1].Note != "b" || items[1].Secret != "s2" {
			t.Fatalf("rows after the submission: %+v; want row 11 kept and row 12 untouched", items)
		}
	})
}
