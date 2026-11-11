package form_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/goiridium/iridium/bootstrap/batch"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/context/ctxForm"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/field/components"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/network/sse"
	"github.com/goiridium/iridium/network/wrapper"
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

// A Halt from a live callback showed a toast titled "Action failed", though no
// action ran: it is titled with the halt's message now. A halted submit still
// says its action failed, with the message beneath.
func TestHaltToastSaysAnActionFailedOnlyForASubmit(t *testing.T) {
	previousBroker := sse.GlobalBroker
	t.Cleanup(func() { sse.GlobalBroker = previousBroker })

	// toasts serves request and returns the toasts it sent.
	toasts := func(t *testing.T, mux *http.ServeMux, request *http.Request) string {
		t.Helper()
		if _, err := request.Cookie(config.Config.AnonCookieName()); err != nil {
			request.AddCookie(&http.Cookie{Name: config.Config.AnonCookieName(), Value: "halt-toast-session"})
		}
		broker := sse.NewBroker()
		mux.ServeHTTP(httptest.NewRecorder(), request)
		var sent []string
		for {
			select {
			case message := <-broker.Notifier:
				if strings.Contains(message.Content, `"type":"notify"`) {
					sent = append(sent, message.Content)
				}
			default:
				if len(sent) == 0 {
					t.Fatal("the halt sent no toast")
				}
				return strings.Join(sent, "\n")
			}
		}
	}

	t.Run("live", func(t *testing.T) {
		configureStatefulForms(t)
		batch.RegisterUserType[liveHaltModel]()
		viewdefaults.RegisterDefaultViews()
		definition := form.NewForm[liveHaltModel](nil).
			Operation(enum.FormOperationCreate.String()).
			FEID("live-halt-toast").
			Schema(
				components.NewInputResolvable[liveHaltModel, string]("Name").Live().
					AfterStateUpdated(func(state string, ctx *ctxForm.Field[liveHaltModel]) (string, error) {
						return state, ctx.Halt("Lookup failed")
					}),
			)
		resolvable := form.NewFormResolvable("live-halt-toast", definition)
		mux := http.NewServeMux()
		form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
		checkpoint, cookies := renderStatefulForm(t, resolvable, "/live-halt-toast/form")
		request := statefulFormRequest[liveHaltModel](
			t, http.MethodPost, "/live-halt-toast/form/live?feid=live-halt-toast", checkpoint, cookies, "",
			url.Values{"Name": {"typed"}}, []string{"Name"}, nil,
		)
		request.Header.Set("HX-Request", "true")
		request.Header.Set("X-Iridium-Field", "Name")

		sent := toasts(t, mux, request)
		if strings.Contains(sent, "Action failed") {
			t.Fatalf("a live halt's toast says an action failed: %s", sent)
		}
		if !strings.Contains(sent, "Lookup failed") {
			t.Fatalf("a live halt's toast lost its message: %s", sent)
		}
	})

	t.Run("submit", func(t *testing.T) {
		configureStatefulForms(t)
		batch.RegisterUserType[haltEditModel]()
		viewdefaults.RegisterDefaultViews()
		rows := []haltEditModel{{ID: 1, Name: "stored name"}}
		definition := form.NewForm[haltEditModel](slicedriver.NewSliceDriver(&rows, nil)).
			FEID("halt-toast").Operation("edit").
			Schema(components.NewInputResolvable[haltEditModel, string]("Name")).
			Action(func(ctx *ctxForm.FormSubmit[haltEditModel]) error {
				return ctx.Halt("Reopen this record before editing")
			})
		resolvable := form.NewFormResolvable("halt-toast/{id}", definition)
		mux := http.NewServeMux()
		form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
		initial := httptest.NewRequest(http.MethodGet, "/halt-toast/1/form", nil)
		initial.SetPathValue("id", "1")
		checkpoint, cookies := renderStatefulFormRequest(t, resolvable, initial)
		request := statefulFormRequest[haltEditModel](t, http.MethodPost, "/halt-toast/1/form/action?feid=halt-toast", checkpoint, cookies, "",
			url.Values{"Name": {"unsaved draft"}}, []string{"Name"}, nil)
		request.Header.Set("HX-Request", "true")
		request.Header.Set("HX-Current-URL", "/halt-toast/1/edit")

		sent := toasts(t, mux, request)
		if !strings.Contains(sent, "Action failed") || !strings.Contains(sent, "Reopen this record before editing") {
			t.Fatalf("a halted submit's toast should say its action failed, with the message: %s", sent)
		}
	})
}
