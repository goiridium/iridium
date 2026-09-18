package form_test

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form"
)

type modalLiveModel struct {
	ID          string
	Name        string
	Conditional string
}

func (m modalLiveModel) GetID() string {
	return m.ID
}

func TestRecordModalLiveRequestUsesTheInitialRecordDefinition(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[modalLiveModel]()

	records := []modalLiveModel{{ID: "42", Name: "before", Conditional: "kept"}}
	recordDriver := slicedriver.NewSliceDriver(&records, &sync.RWMutex{})
	var liveModelID string
	definition := form.NewForm[modalLiveModel](recordDriver).
		Operation("edit").
		FEID("modal-live-form").
		Schema(
			components.NewInputResolvable[modalLiveModel, string]("Name").
				Live().
				AfterStateUpdated(func(state string, ctx *ctxForm.Field[modalLiveModel]) (string, error) {
					if ctx.Model != nil {
						liveModelID = ctx.Model.ID
					}
					return state, nil
				}),
			components.NewInputResolvable[modalLiveModel, string]("Conditional").HiddenFn(func(ctx *ctxForm.Field[modalLiveModel]) bool {
				return ctx.Model == nil || ctx.Model.Conditional == ""
			}),
		)
	resolvable := form.NewFormResolvable[modalLiveModel]("modal/{id}", definition)
	resolvable.WithModalChrome("Edit record", "")

	initialRequest := httptest.NewRequest(http.MethodGet, "/modal/42/form", nil)
	initialRequest.SetPathValue("id", "42")
	initial, cookies := renderStatefulFormRequest(t, resolvable, initialRequest)

	liveRequest := statefulFormRequest[modalLiveModel](
		t,
		http.MethodPost,
		"/modal/42/form/live",
		initial,
		cookies,
		"modal-live",
		map[string][]string{"Name": {"after"}},
		[]string{"Name"},
		nil,
	)
	liveRequest.SetPathValue("id", "42")
	liveRequest.Header.Set("X-Iridium-Field", "Name")

	response := httptest.NewRecorder()
	live, err := bootstrap.ResolveConcreteWithRequest[
		*form.FormResolvable[modalLiveModel],
		*form.FormConcrete,
		*ctxForm.FormSubmit[modalLiveModel],
	](response, liveRequest, resolvers.FormResolverLive, resolvable)
	if err != nil {
		t.Fatalf("record-backed modal live request failed: %v", err)
	}
	if live.StateRevision != initial.StateRevision+1 {
		t.Fatalf("live response revision = %d, want %d", live.StateRevision, initial.StateRevision+1)
	}
	if got := len(live.FieldsArr); got != 2 {
		t.Fatalf("live response rendered %d fields, want the same two fields as the modal fill", got)
	}
	if liveModelID != "42" {
		t.Fatalf("live callback saw model ID %q, want the initial modal record", liveModelID)
	}
}
