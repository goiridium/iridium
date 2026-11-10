package form_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	viewdefaults "github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/field/layout/repeater"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/formstate"
	"github.com/iridiumgo/iridium/network/wrapper"
)

// A repeater's add commands were each checked against the row count before
// the request's first command, and then counted against the maximum sealed
// at the last render. One request with several adds could therefore pass a
// maximum that had gone down since (a MaxCountFn that reads the account's
// plan, say). Each command is now held to the current bounds, counting the
// rows the commands before it added.
func TestRepeaterAddsInOneRequestStayWithinTheCurrentMaximum(t *testing.T) {
	for name, tc := range map[string]struct {
		adds int
		want int
	}{
		"two adds within the maximum": {adds: 2, want: http.StatusOK},
		"three adds past it":          {adds: 3, want: http.StatusBadRequest},
	} {
		t.Run(name, func(t *testing.T) {
			configureStatefulForms(t)
			batch.RegisterUserType[repCountModel]()
			viewdefaults.RegisterDefaultViews()
			limit := 5
			rows := []repCountModel{{ID: 1, Title: "t"}}
			definition := form.NewForm[repCountModel](slicedriver.NewSliceDriver(&rows, nil)).FEID("rc").Operation("edit").Schema(
				components.NewInputResolvable[repCountModel, string]("Title"),
				repeater.NewRepeaterResolvable[repCountModel]("Lines").
					MaxCountFn(func(*ctxForm.FormSubmit[repCountModel]) int { return limit }).
					Schema(components.NewInputResolvable[repCountModel, string]("Text")),
			)
			h := &repCountHarness{mux: http.NewServeMux()}
			h.resolvable = form.NewFormResolvable("rc/{id}", definition)
			form.RegisterRoutes(h.resolvable, wrapper.NewGeneralMux(h.mux))

			// The page renders while the maximum is 5, and it is 2 by the
			// time the adds arrive.
			checkpoint, cookies, _ := h.render(t)
			limit = 2

			commands := make([]formstate.StructuralCommand, tc.adds)
			for i := range commands {
				commands[i] = formstate.StructuralCommand{Type: formstate.StructuralCommandAdd, Path: "Lines"}
			}
			meta, err := json.Marshal(formstate.SubmissionMeta{Version: formstate.SubmissionMetaProtocolVersion, Commands: commands})
			if err != nil {
				t.Fatal(err)
			}
			request := statefulFormRequest[repCountModel](t, http.MethodPost, "/rc/1/form?feid=rc", checkpoint, cookies, "",
				url.Values{"Title": {"t"}}, nil, url.Values{form.MetaFieldName: {string(meta)}})
			request.Header.Set("HX-Request", "true")
			response := httptest.NewRecorder()
			h.mux.ServeHTTP(response, request)

			if response.Code != tc.want {
				t.Fatalf("%d adds with a maximum of 2: status %d, body %q; want %d", tc.adds, response.Code, firstBodyLine(response.Body.String()), tc.want)
			}
			if tc.want == http.StatusBadRequest && !strings.Contains(response.Body.String(), "That change could not be applied.") {
				t.Fatalf("refusal body %q; want the refused-change message", firstBodyLine(response.Body.String()))
			}
		})
	}
}
