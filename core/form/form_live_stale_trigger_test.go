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
	"github.com/iridiumgo/iridium/core/formstate"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type staleLiveModel struct {
	ID     uint
	Mode   string
	Detail string
}

// The browser renders a field's live wiring from the previous response. Here
// Detail is live only while Mode is "advanced": the user switches Mode (not a
// live field, so no request) and then edits Detail, whose live request now
// arrives for a field that is no longer live. That used to be a generic 500
// ("live callback not permitted for field"). The form now keeps the edit and
// re-renders without running Detail's live callback.
func TestLiveRequestFromFieldThatIsNoLongerLiveRerenders(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[staleLiveModel]()
	viewdefaults.RegisterDefaultViews()

	callbacks := 0
	definition := form.NewForm[staleLiveModel](nil).
		Operation(enum.FormOperationCreate.String()).
		FEID("stale-live").
		Schema(
			components.NewInputResolvable[staleLiveModel, string]("Mode"),
			components.NewInputResolvable[staleLiveModel, string]("Detail").
				LiveFn(func(ctx *ctxForm.Field[staleLiveModel]) bool {
					mode, _ := ctx.GetRaw("Mode")
					return mode == "advanced"
				}).
				AfterStateUpdated(func(state string, _ *ctxForm.Field[staleLiveModel]) (string, error) {
					callbacks++
					return "server:" + state, nil
				}),
		).
		FillState(func(ctx *ctxForm.FormSubmit[staleLiveModel]) error {
			return ctx.SetStateValue("Mode", formstate.Present("advanced"))
		})
	resolvable := form.NewFormResolvable("stale-live", definition)
	mux := http.NewServeMux()
	form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))

	checkpoint, cookies := renderStatefulForm(t, resolvable, "/stale-live/form")

	live := func(mode string) *httptest.ResponseRecorder {
		t.Helper()
		request := statefulFormRequest[staleLiveModel](
			t, http.MethodPost, "/stale-live/form/live?feid=stale-live", checkpoint, cookies, "",
			url.Values{"Mode": {mode}, "Detail": {"typed"}}, []string{"Mode", "Detail"}, nil,
		)
		request.Header.Set("HX-Request", "true")
		request.Header.Set("X-Iridium-Field", "Detail")
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, request)
		return response
	}

	stale := live("simple")
	if stale.Code != http.StatusOK {
		t.Fatalf("stale live trigger: status %d, body %q", stale.Code, firstBodyLine(stale.Body.String()))
	}
	if callbacks != 0 {
		t.Fatalf("the live callback of a field that is no longer live ran %d times", callbacks)
	}
	if body := stale.Body.String(); !strings.Contains(body, `value="typed"`) || strings.Contains(body, "server:typed") {
		t.Fatalf("expected the edit to be kept without the live callback, got %q", firstBodyLine(body))
	}

	// Control: while the field is still live, the same request runs the callback.
	if eligible := live("advanced"); eligible.Code != http.StatusOK || callbacks != 1 ||
		!strings.Contains(eligible.Body.String(), "server:typed") {
		t.Fatalf("eligible live trigger: status %d, callbacks %d", eligible.Code, callbacks)
	}
}
