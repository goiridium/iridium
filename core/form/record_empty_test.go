package form_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"github.com/goiridium/iridium/bootstrap/batch"
	"github.com/goiridium/iridium/bootstrap/resolvers"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/field/layout/repeater"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/formstate"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/network/wrapper"
)

type emptyRecord struct {
	ID    uint
	Name  string
	Note  string
	Pick  string
	Plain string
	Limit *int
	Tags  []string
}

// A field the record stores empty showed its DefaultValue, so saving an edit
// to another field stored that default: no choice quietly became the default
// choice. A default is only for a value that was never stored.
func TestARecordsEmptyValuesAreKeptOverDefaults(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[emptyRecord]()
	viewdefaults.RegisterDefaultViews()

	options := []collections.Pair[string, string]{{Key: "a", Value: "Alpha"}, {Key: "b", Value: "Beta"}}
	rows := []emptyRecord{{ID: 7, Name: "before"}}
	definition := form.New[emptyRecord](slicedriver.New(&rows, nil)).ID("empties").Operation("edit").Schema(
		fields.NewInput[emptyRecord]("Name"),
		fields.NewInput[emptyRecord]("Note").DefaultValue("a default note"),
		fields.NewSelect[emptyRecord]("Pick").Options(options).DefaultValue("a"),
		fields.NewSelect[emptyRecord]("Plain").Native().Options(options).DefaultValue("b"),
		fields.NewInput[emptyRecord]("Limit").Integer().DefaultValueAs(5),
		fields.NewSelect[emptyRecord]("Tags").Options(options).Multiple().Min(0).DefaultValueAs([]string{"a", "b"}),
		// Not on the model: nothing was stored, so its default still shows.
		fields.NewInput[emptyRecord]("Reason").DefaultValue("typo").Dehydrated(false),
	)
	resolvable := form.NewFormResolvable("rows/{id}", definition)
	mux := http.NewServeMux()
	form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))

	open := httptest.NewRequest(http.MethodGet, "/rows/7/form", nil)
	open.SetPathValue("id", "7")
	checkpoint, cookies := renderStatefulFormRequest(t, resolvable, open)
	want := map[string]string{"Name": "before", "Reason": "typo"}
	for _, field := range checkpoint.FieldsArr {
		if got := strings.Join(field.GetValue(), ","); got != want[field.GetFormName()] {
			t.Errorf("%s shows %q, want %q", field.GetFormName(), got, want[field.GetFormName()])
		}
		if selected, ok := field.(*fields.SelectConcrete); ok && len(selected.AlpineKeysArr) != 0 {
			t.Errorf("%s selects %q, want nothing", field.GetFormName(), selected.AlpineKeysArr)
		}
	}

	// A browser submits its empty inputs too.
	request := statefulFormRequest[emptyRecord](t, http.MethodPost, "/rows/7/form/action?feid=empties", checkpoint, cookies, "",
		url.Values{"Name": {"after"}, "Note": {""}, "Pick": {""}, "Plain": {""}, "Limit": {""}, "Tags": {""}}, []string{"Name"}, nil)
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	if response.Code >= http.StatusBadRequest {
		t.Fatalf("the save was refused: status %d, body %q", response.Code, firstBodyLine(response.Body.String()))
	}
	if len(rows[0].Tags) == 0 {
		rows[0].Tags = nil
	}
	if saved := (emptyRecord{ID: 7, Name: "after"}); len(rows) != 1 || !reflect.DeepEqual(rows[0], saved) {
		t.Fatalf("renaming the record stored %+v, want only its name changed", rows)
	}
}

// A form for a new record has nothing stored, so its defaults show.
func TestANewRecordsFormShowsDefaults(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[emptyRecord]()
	viewdefaults.RegisterDefaultViews()

	var rows []emptyRecord
	resolvable := form.NewFormResolvable("rows/{id}", form.New[emptyRecord](slicedriver.New(&rows, nil)).ID("new").Operation("create").Schema(
		fields.NewInput[emptyRecord]("Note").DefaultValue("a default note"),
	))
	open := httptest.NewRequest(http.MethodGet, "/rows/7/form", nil)
	open.SetPathValue("id", "7")
	checkpoint, _ := renderStatefulFormRequest(t, resolvable, open)
	if got := strings.Join(checkpoint.FieldsArr[0].GetValue(), ","); got != "a default note" {
		t.Fatalf("Note shows %q, want its default", got)
	}
}

// Stored rows keep their empty values, and a row added to the open form takes
// the defaults, even in a stored row's old place.
func TestOnlyAddedRowsTakeDefaults(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[keptRowsModel]()
	viewdefaults.RegisterDefaultViews()
	rows := []keptRowsModel{{ID: 1, Items: []keptRow{storedRow(11, "", "s1"), storedRow(12, "", "s2")}}}
	resolvable := form.NewFormResolvable("rows/{id}", form.New[keptRowsModel](slicedriver.New(&rows, nil)).ID("rows").Operation("edit").Schema(
		repeater.NewRepeater[keptRowsModel]("Items").Deletable().Schema(fields.NewInput[keptRowsModel]("Note").DefaultValue("fresh")),
	))
	open := httptest.NewRequest(http.MethodGet, "/rows/1/form", nil)
	open.SetPathValue("id", "1")
	checkpoint, cookies := renderStatefulFormRequest(t, resolvable, open)
	if got, want := rowNotes(checkpoint), map[string]string{"Items[0].Note": "", "Items[1].Note": ""}; !reflect.DeepEqual(got, want) {
		t.Errorf("the stored rows show %v, want their empty notes", got)
	}

	meta, err := json.Marshal(formstate.SubmissionMeta{
		Version: formstate.SubmissionMetaProtocolVersion,
		Commands: []formstate.StructuralCommand{
			{Type: formstate.StructuralCommandRemove, Path: "Items", ItemID: keptRowItemIDs(checkpoint)[0]},
			{Type: formstate.StructuralCommandAdd, Path: "Items"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	live := statefulFormRequest[keptRowsModel](t, http.MethodPost, "/rows/1/form/live?feid=rows", checkpoint, cookies, "",
		url.Values{"Items[0].Note": {""}, "Items[1].Note": {""}}, nil, url.Values{form.MetaFieldName: {string(meta)}})
	live.SetPathValue("id", "1")
	live.Header.Set("X-Iridium-Field", "Items")
	changed, err := registry.ResolveConcreteWithRequest[*form.FormResolvable[keptRowsModel], *form.FormConcrete, *ctxform.FormSubmit[keptRowsModel]](
		httptest.NewRecorder(), live, resolvers.FormResolverLive, resolvable,
	)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := rowNotes(changed), map[string]string{"Items[0].Note": "", "Items[1].Note": "fresh"}; !reflect.DeepEqual(got, want) {
		t.Errorf("with the first row removed and one added, the rows show %v, want %v", got, want)
	}
}

// rowNotes returns the value of each repeater row's Note by form name.
func rowNotes(concrete *form.FormConcrete) map[string]string {
	notes := map[string]string{}
	var walk func([]field.IField)
	walk = func(all []field.IField) {
		for _, f := range all {
			if strings.HasSuffix(f.GetFormName(), "].Note") {
				notes[f.GetFormName()] = strings.Join(f.GetValue(), ",")
			}
			if layout, ok := f.(interface{ GetFields() []field.IField }); ok {
				walk(layout.GetFields())
			}
		}
	}
	walk(concrete.FieldsArr)
	return notes
}
