package form_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	viewdefaults "github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/network/wrapper"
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

// An edit form saves into the record its route names. A form field on the ID
// (a tagged ID, or a key the create form lets users choose) sent another
// record's ID in the body, and that ID won: the save overwrote the other
// record with this form's values.
func TestEditFormSavesIntoTheRouteRecord(t *testing.T) {
	t.Run("tagged ID", func(t *testing.T) {
		rows := []taggedIDModel{{ID: 1, Name: "one"}, {ID: 2, Name: "two"}}
		code := saveWithSubmittedID(t, &rows, "1", "2", "id",
			components.NewInputResolvable[taggedIDModel, uint]("id"),
			components.NewInputResolvable[taggedIDModel, string]("Name"))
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
			components.NewInputResolvable[codedModel, string]("Code"),
			components.NewInputResolvable[codedModel, string]("Name"))
		if rows[1] != (codedModel{Code: "fr", Name: "France"}) {
			t.Fatalf("editing de changed fr: %+v (status %d)", rows, code)
		}
		if code != http.StatusOK || rows[0] != (codedModel{Code: "de", Name: "changed"}) {
			t.Fatalf("editing de: status %d, rows %+v, want de saved with the new name", code, rows)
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

	definition := form.NewForm[T](slicedriver.NewSliceDriver(rows, nil)).
		FEID("record-id").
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
