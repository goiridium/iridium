package form_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	viewdefaults "github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type liveTriggerModel struct {
	ID     uint
	Detail string
}

// A live request names the field that changed in X-Iridium-Field. Without
// that header, or with one too long to be a field's name, the request is
// malformed, but it answered 500 as if the server had failed; a field the
// form doesn't have already answered 400. All three are 400s.
func TestALiveRequestWithoutItsFieldIsABadRequest(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[liveTriggerModel]()
	viewdefaults.RegisterDefaultViews()

	definition := form.NewForm[liveTriggerModel](nil).
		Operation(enum.FormOperationCreate.String()).
		FEID("live-trigger").
		Schema(components.NewInputResolvable[liveTriggerModel, string]("Detail").Live())
	resolvable := form.NewFormResolvable("live-trigger", definition)
	mux := http.NewServeMux()
	form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
	checkpoint, cookies := renderStatefulForm(t, resolvable, "/live-trigger/form")

	for name, field := range map[string]string{
		"no field":      "",
		"a long field":  strings.Repeat("x", 300),
		"unknown field": "Missing",
	} {
		t.Run(name, func(t *testing.T) {
			request := statefulFormRequest[liveTriggerModel](
				t, http.MethodPost, "/live-trigger/form/live?feid=live-trigger", checkpoint, cookies, "",
				url.Values{"Detail": {"typed"}}, []string{"Detail"}, nil,
			)
			request.Header.Set("HX-Request", "true")
			if field != "" {
				request.Header.Set("X-Iridium-Field", field)
			}
			response := httptest.NewRecorder()
			mux.ServeHTTP(response, request)
			if response.Code != http.StatusBadRequest {
				t.Fatalf("status %d, want 400; body %q", response.Code, firstBodyLine(response.Body.String()))
			}
		})
	}
}
