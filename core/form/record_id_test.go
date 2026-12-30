package form_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"testing"
	"uuid"

	"github.com/goiridium/iridium/bootstrap/batch"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/network/wrapper"
)

type taggedIDModel struct {
	ID   uint `form:"id"`
	Name string
}

// codedModel is keyed by a code through the IDAware methods; it has no field
// named ID.
type codedModel struct {
	Code string
	Name string
}

func (m *codedModel) GetID() string   { return m.Code }
func (m *codedModel) SetID(id string) { m.Code = id }

// keyedByGetID is keyed by a code that only GetID reads: it has no SetID and
// no field named ID, so a save can't be given the record's key.
type keyedByGetID struct {
	Code string
	Name string
}

func (m keyedByGetID) GetID() string { return m.Code }

// regionKeyed is keyed by two fields together.
type regionKeyed struct {
	Region string
	Code   string
	Name   string
}

func (m regionKeyed) GetID() string { return m.Region + "-" + m.Code }

// An edit form saves into the record its route names, so a changed key was
// dropped without a word: the name was saved, and the code was back when the
// form returned. A field on the key is read-only there, and a submission that
// changes it (another record's ID, say) is refused, like one that changes any
// read-only field.
func TestEditFormLocksTheRecordsKey(t *testing.T) {
	t.Run("tagged ID", func(t *testing.T) {
		rows := []taggedIDModel{{ID: 1, Name: "one"}, {ID: 2, Name: "two"}}
		editKeyedRecord(t, &rows, "1", []string{"id"}, "2",
			func(row taggedIDModel) taggedIDModel { row.Name = "changed"; return row },
			fields.NewInput[taggedIDModel]("id"),
			fields.NewInput[taggedIDModel]("Name"))
	})
	t.Run("ID of an embedded struct", func(t *testing.T) {
		rows := []embeddedIDModel{{KeyBase: KeyBase{ID: 1}, Name: "one"}, {KeyBase: KeyBase{ID: 2}, Name: "two"}}
		editKeyedRecord(t, &rows, "1", []string{"ID"}, "2",
			func(row embeddedIDModel) embeddedIDModel { row.Name = "changed"; return row },
			fields.NewInput[embeddedIDModel]("ID"),
			fields.NewInput[embeddedIDModel]("Name"))
	})
	t.Run("key through IDAware", func(t *testing.T) {
		rows := []codedModel{{Code: "de", Name: "Germany"}, {Code: "fr", Name: "France"}}
		editKeyedRecord(t, &rows, "de", []string{"Code"}, "fr",
			func(row codedModel) codedModel { row.Name = "changed"; return row },
			fields.NewInput[codedModel]("Code"),
			fields.NewInput[codedModel]("Name"))
	})
	t.Run("key through GetID alone", func(t *testing.T) {
		rows := []keyedByGetID{{Code: "de", Name: "Germany"}, {Code: "fr", Name: "France"}}
		editKeyedRecord(t, &rows, "de", []string{"Code"}, "fr",
			func(row keyedByGetID) keyedByGetID { row.Name = "changed"; return row },
			fields.NewInput[keyedByGetID]("Code"),
			fields.NewInput[keyedByGetID]("Name"))
	})
	t.Run("key of two fields", func(t *testing.T) {
		rows := []regionKeyed{{Region: "eu", Code: "de", Name: "Germany"}, {Region: "eu", Code: "fr", Name: "France"}}
		editKeyedRecord(t, &rows, "eu-de", []string{"Region", "Code"}, "fr",
			func(row regionKeyed) regionKeyed { row.Name = "changed"; return row },
			fields.NewSelect[regionKeyed]("Region").Options([]collections.Pair[string, string]{collections.Option("eu", "Europe"), collections.Option("fr", "France")}),
			fields.NewInput[regionKeyed]("Code"),
			fields.NewInput[regionKeyed]("Name"))
	})
}

// KeyBase stands for gorm.Model, which models embed for their ID.
type KeyBase struct{ ID uint }

type embeddedIDModel struct {
	KeyBase
	Name string
}

// editKeyedRecord opens the edit form of record routeID and checks that only
// its keys are read-only, that a submission with otherID in one of them stores
// nothing, and that one that leaves them alone saves the changed name.
func editKeyedRecord[T comparable](t *testing.T, rows *[]T, routeID string, keys []string, otherID string, renamed func(T) T, schema ...field.IFormFieldResolvable[T]) {
	t.Helper()
	configureStatefulForms(t)
	batch.RegisterUserType[T]()
	viewdefaults.RegisterDefaultViews()

	definition := form.New[T](slicedriver.New(rows, nil)).
		ID("record-id").
		Operation("edit").
		Schema(schema...)
	resolvable := form.NewFormResolvable("record-id/{id}", definition)
	mux := http.NewServeMux()
	form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))

	initial := httptest.NewRequest(http.MethodGet, "/record-id/"+routeID+"/form", nil)
	initial.SetPathValue("id", routeID)
	checkpoint, cookies := renderStatefulFormRequest(t, resolvable, initial)
	for _, f := range checkpoint.FieldsArr {
		if isKey := slices.Contains(keys, f.GetFormName()); f.IsReadOnly() != isKey {
			t.Errorf("%s is read-only: %v, want %v", f.GetFormName(), f.IsReadOnly(), isKey)
		}
	}

	submit := func(values url.Values) int {
		request := statefulFormRequest[T](t, http.MethodPost, "/record-id/"+routeID+"/form/action?feid=record-id", checkpoint, cookies, "",
			values, []string{"Name"}, nil)
		request.Header.Set("HX-Request", "true")
		request.Header.Set("HX-Current-URL", "/record-id/"+routeID+"/edit")
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, request)
		return response.Code
	}
	stored := slices.Clone(*rows)
	for _, key := range keys {
		if code := submit(url.Values{key: {otherID}, "Name": {"changed"}}); code != http.StatusBadRequest || !slices.Equal(*rows, stored) {
			t.Fatalf("submitting %q as %s: status %d, rows %+v; want it refused and nothing stored", otherID, key, code, *rows)
		}
	}
	if code := submit(url.Values{"Name": {"changed"}}); code != http.StatusOK || (*rows)[0] != renamed(stored[0]) || (*rows)[1] != stored[1] {
		t.Fatalf("submitting a new name: status %d, rows %+v; want it saved with its key", code, *rows)
	}
}

// Only a stored record's key is locked: a new record takes the one typed.
func TestACreateFormTakesATypedKey(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[codedModel]()
	viewdefaults.RegisterDefaultViews()
	rows := []codedModel{{Code: "de", Name: "Germany"}}
	definition := form.New[codedModel](slicedriver.New(&rows, nil)).ID("new-country").Operation("create").
		Schema(fields.NewInput[codedModel]("Code"), fields.NewInput[codedModel]("Name"))
	resolvable := form.NewFormResolvable("countries", definition)
	mux := http.NewServeMux()
	form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
	checkpoint, cookies := renderStatefulForm(t, resolvable, "/countries/form")
	if checkpoint.FieldsArr[0].IsReadOnly() {
		t.Fatal("a new record's key is read-only")
	}
	request := statefulFormRequest[codedModel](t, http.MethodPost, "/countries/form/action?feid=new-country", checkpoint, cookies, "",
		url.Values{"Code": {"fr"}, "Name": {"France"}}, []string{"Code", "Name"}, nil)
	request.Header.Set("HX-Request", "true")
	request.Header.Set("HX-Current-URL", "/countries/create")
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	if response.Code != http.StatusOK || len(rows) != 2 || rows[1] != (codedModel{Code: "fr", Name: "France"}) {
		t.Fatalf("status %d, rows %+v; want the new record stored under its key", response.Code, rows)
	}
}

type uuidKeyedModel struct {
	ID   uuid.UUID
	Name string
}

// An edit form over a model keyed by a UUID (or any other array key) could
// never be saved: the route's ID string was decoded into the [16]byte ID
// field, which fails, so every submit answered 500 and nothing was stored.
func TestEditFormSavesAUUIDKeyedRecord(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[uuidKeyedModel]()
	viewdefaults.RegisterDefaultViews()
	id := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")
	other := uuid.MustParse("6ba7b810-9dad-11d1-80b4-00c04fd430c8")
	rows := []uuidKeyedModel{{ID: id, Name: "old"}, {ID: other, Name: "other"}}
	definition := form.New[uuidKeyedModel](slicedriver.New(&rows, nil)).
		ID("uuid").
		Operation("edit").
		Schema(fields.NewInput[uuidKeyedModel]("Name"))
	resolvable := form.NewFormResolvable("uuid/{id}", definition)
	mux := http.NewServeMux()
	form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))

	initial := httptest.NewRequest(http.MethodGet, "/uuid/"+id.String()+"/form", nil)
	initial.SetPathValue("id", id.String())
	checkpoint, cookies := renderStatefulFormRequest(t, resolvable, initial)
	request := statefulFormRequest[uuidKeyedModel](t, http.MethodPost, "/uuid/"+id.String()+"/form/action?feid=uuid", checkpoint, cookies, "",
		url.Values{"Name": {"new"}}, []string{"Name"}, nil)
	request.Header.Set("HX-Request", "true")
	request.Header.Set("HX-Current-URL", "/uuid/"+id.String()+"/edit")
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	if response.Code != http.StatusOK || rows[0] != (uuidKeyedModel{ID: id, Name: "new"}) || rows[1] != (uuidKeyedModel{ID: other, Name: "other"}) {
		t.Fatalf("status %d, body %q, rows %+v; want the UUID-keyed record saved", response.Code, firstBodyLine(response.Body.String()), rows)
	}
}
