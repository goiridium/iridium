package form_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"uuid"

	"github.com/goiridium/iridium/bootstrap/batch"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core"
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

// An edit form saves into the record its route names. A form field on the ID
// (a tagged ID, or a key the create form lets users choose) sent another
// record's ID in the body, and that ID won: the save overwrote the other
// record with this form's values.
func TestEditFormSavesIntoTheRouteRecord(t *testing.T) {
	t.Run("tagged ID", func(t *testing.T) {
		rows := []taggedIDModel{{ID: 1, Name: "one"}, {ID: 2, Name: "two"}}
		code := saveWithSubmittedID(t, &rows, "1", "2", "id",
			fields.NewInput[taggedIDModel]("id"),
			fields.NewInput[taggedIDModel]("Name"))
		if rows[1] != (taggedIDModel{ID: 2, Name: "two"}) {
			t.Fatalf("editing record 1 changed record 2: %+v (status %d)", rows, code)
		}
		if code != http.StatusOK || rows[0] != (taggedIDModel{ID: 1, Name: "changed"}) {
			t.Fatalf("editing record 1: status %d, rows %+v, want record 1 saved with the new name", code, rows)
		}
	})
	t.Run("key through IDAware", func(t *testing.T) {
		rows := []codedModel{{Code: "de", Name: "Germany"}, {Code: "fr", Name: "France"}}
		code := saveWithSubmittedID(t, &rows, "de", "fr", "Code",
			fields.NewInput[codedModel]("Code"),
			fields.NewInput[codedModel]("Name"))
		if rows[1] != (codedModel{Code: "fr", Name: "France"}) {
			t.Fatalf("editing de changed fr: %+v (status %d)", rows, code)
		}
		if code != http.StatusOK || rows[0] != (codedModel{Code: "de", Name: "changed"}) {
			t.Fatalf("editing de: status %d, rows %+v, want de saved with the new name", code, rows)
		}
	})
	// Without SetID the record's key can't be put back, so a save that
	// changes it is refused rather than written over the record it names.
	t.Run("key through GetID alone", func(t *testing.T) {
		rows := []keyedByGetID{{Code: "de", Name: "Germany"}, {Code: "fr", Name: "France"}}
		code := saveWithSubmittedID(t, &rows, "de", "de", "Code",
			fields.NewInput[keyedByGetID]("Code"),
			fields.NewInput[keyedByGetID]("Name"))
		if code != http.StatusOK || rows[0] != (keyedByGetID{Code: "de", Name: "changed"}) {
			t.Fatalf("editing de's name: status %d, rows %+v, want de saved with the new name", code, rows)
		}
		code = saveWithSubmittedID(t, &rows, "de", "fr", "Code",
			fields.NewInput[keyedByGetID]("Code"),
			fields.NewInput[keyedByGetID]("Name"))
		if rows[1] != (keyedByGetID{Code: "fr", Name: "France"}) {
			t.Fatalf("editing de changed fr: %+v (status %d)", rows, code)
		}
		if code == http.StatusOK || rows[0] != (keyedByGetID{Code: "de", Name: "changed"}) {
			t.Fatalf("moving de to fr's code: status %d, rows %+v, want the save refused", code, rows)
		}
	})
}

// saveWithSubmittedID opens the edit form of record routeID and submits it
// with idControl set to otherID and a new name.
func saveWithSubmittedID[T core.Model](t *testing.T, rows *[]T, routeID, otherID, idControl string, fields ...field.IFormFieldResolvable[T]) int {
	t.Helper()
	configureStatefulForms(t)
	batch.RegisterUserType[T]()
	viewdefaults.RegisterDefaultViews()

	definition := form.New[T](slicedriver.New(rows, nil)).
		ID("record-id").
		Operation("edit").
		Schema(fields...)
	resolvable := form.NewFormResolvable("record-id/{id}", definition)
	mux := http.NewServeMux()
	form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))

	initial := httptest.NewRequest(http.MethodGet, "/record-id/"+routeID+"/form", nil)
	initial.SetPathValue("id", routeID)
	checkpoint, cookies := renderStatefulFormRequest(t, resolvable, initial)
	request := statefulFormRequest[T](t, http.MethodPost, "/record-id/"+routeID+"/form/action?feid=record-id", checkpoint, cookies, "",
		url.Values{idControl: {otherID}, "Name": {"changed"}}, []string{idControl, "Name"}, nil)
	request.Header.Set("HX-Request", "true")
	request.Header.Set("HX-Current-URL", "/record-id/"+routeID+"/edit")
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	return response.Code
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
