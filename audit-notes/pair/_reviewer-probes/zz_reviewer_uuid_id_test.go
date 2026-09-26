package form_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/google/uuid"
	"github.com/iridiumgo/iridium/bootstrap/batch"
	viewdefaults "github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type rvUUIDModel struct {
	ID   uuid.UUID
	Name string
}

// Reviewer probe: an edit form over a model whose ID is a uuid.UUID.
func TestReviewerEditFormWithUUIDID(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[rvUUIDModel]()
	viewdefaults.RegisterDefaultViews()
	id := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")
	rows := []rvUUIDModel{{ID: id, Name: "old"}}
	definition := form.NewForm[rvUUIDModel](slicedriver.NewSliceDriver(&rows, nil)).
		FEID("uuid").
		Operation("edit").
		Schema(components.NewInputResolvable[rvUUIDModel, string]("Name"))
	resolvable := form.NewFormResolvable("uuid/{id}", definition)
	mux := http.NewServeMux()
	form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))

	initial := httptest.NewRequest(http.MethodGet, "/uuid/"+id.String()+"/form", nil)
	initial.SetPathValue("id", id.String())
	checkpoint, cookies := renderStatefulFormRequest(t, resolvable, initial)
	request := statefulFormRequest[rvUUIDModel](t, http.MethodPost, "/uuid/"+id.String()+"/form/action?feid=uuid", checkpoint, cookies, "",
		url.Values{"Name": {"new"}}, []string{"Name"}, nil)
	request.Header.Set("HX-Request", "true")
	request.Header.Set("HX-Current-URL", "/uuid/"+id.String()+"/edit")
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	t.Logf("status %d body %q rows %+v", response.Code, firstBodyLine(response.Body.String()), rows)
	if response.Code != http.StatusOK || rows[0].Name != "new" || rows[0].ID != id {
		t.Fatalf("editing a uuid-keyed record failed: status %d, rows %+v", response.Code, rows)
	}
}
