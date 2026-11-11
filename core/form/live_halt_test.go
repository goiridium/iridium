package form_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	viewdefaults "github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type liveHaltModel struct {
	ID   uint
	Name string
}

// ctx.Halt from a live field's AfterStateUpdated answered a generic 500
// ("Something went wrong"): the lifecycle dropped the resolved form, so the
// halt's toast was followed by the request-error toast and the form was not
// re-rendered. The form is now re-rendered with the user's change, as a halted
// action is.
func TestHaltFromALiveCallbackRerendersTheForm(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[liveHaltModel]()
	viewdefaults.RegisterDefaultViews()

	definition := form.NewForm[liveHaltModel](nil).
		Operation(enum.FormOperationCreate.String()).
		FEID("live-halt").
		Schema(
			components.NewInputResolvable[liveHaltModel, string]("Name").Live().
				AfterStateUpdated(func(state string, ctx *ctxForm.Field[liveHaltModel]) (string, error) {
					return state, ctx.Halt("Lookup failed")
				}),
		)
	resolvable := form.NewFormResolvable("live-halt", definition)
	mux := http.NewServeMux()
	form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
	checkpoint, cookies := renderStatefulForm(t, resolvable, "/live-halt/form")

	request := statefulFormRequest[liveHaltModel](
		t, http.MethodPost, "/live-halt/form/live?feid=live-halt", checkpoint, cookies, "",
		url.Values{"Name": {"typed"}}, []string{"Name"}, nil,
	)
	request.Header.Set("HX-Request", "true")
	request.Header.Set("X-Iridium-Field", "Name")
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("halted live request: status %d, body %q", response.Code, firstBodyLine(response.Body.String()))
	}
	if response.Header().Get("X-Iridium-Halt") != "true" {
		t.Fatal("a halted live request isn't marked as halted")
	}
	if !strings.Contains(response.Body.String(), `value="typed"`) {
		t.Fatalf("expected the form re-rendered with the user's change, got %q", firstBodyLine(response.Body.String()))
	}
}
