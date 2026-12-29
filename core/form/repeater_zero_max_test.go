package form_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/goiridium/iridium/bootstrap/batch"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/field/layout/repeater"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/formstate"
	"github.com/goiridium/iridium/network/wrapper"
)

// A repeater maximum of 0 meant "no limit" for adds and duplicates, so
// FixedCount(0), MaxCount(0) or a MaxCountFn returning 0 accepted any number
// of rows, while the first render treated 0 as a cap. 0 now allows no rows,
// and NoMaxCount (-1) sets no limit.
func TestRepeaterMaximumOfZeroAllowsNoRows(t *testing.T) {
	for name, tc := range map[string]struct {
		max  int
		want int
	}{
		"MaxCount(0)":          {max: 0, want: 0},
		"MaxCount(NoMaxCount)": {max: -1, want: 1},
	} {
		t.Run(name, func(t *testing.T) {
			configureStatefulForms(t)
			batch.RegisterUserType[repCountModel]()
			viewdefaults.RegisterDefaultViews()
			rows := []repCountModel{{ID: 1, Title: "t"}}
			definition := form.New[repCountModel](slicedriver.New(&rows, nil)).ID("rc").Operation("edit").Schema(
				fields.NewInput[repCountModel]("Title"),
				repeater.NewRepeater[repCountModel]("Lines").MaxCount(tc.max).
					Schema(fields.NewInput[repCountModel]("Text")),
			)
			h := &repCountHarness{mux: http.NewServeMux()}
			h.resolvable = form.NewFormResolvable("rc/{id}", definition)
			form.RegisterRoutes(h.resolvable, wrapper.NewGeneralMux(h.mux))
			checkpoint, cookies, _ := h.render(t)

			meta, err := json.Marshal(formstate.SubmissionMeta{
				Version:  formstate.SubmissionMetaProtocolVersion,
				Commands: []formstate.StructuralCommand{{Type: formstate.StructuralCommandAdd, Path: "Lines"}},
			})
			if err != nil {
				t.Fatal(err)
			}
			request := statefulFormRequest[repCountModel](t, http.MethodPost, "/rc/1/form?feid=rc", checkpoint, cookies, "",
				url.Values{"Title": {"t"}}, nil, url.Values{form.MetaFieldName: {string(meta)}})
			request.Header.Set("HX-Request", "true")
			response := httptest.NewRecorder()
			h.mux.ServeHTTP(response, request)

			body := response.Body.String()
			if rows := strings.Count(body, "data-repeater-index="); response.Code != http.StatusOK || rows != tc.want {
				t.Fatalf("an add under %s: status %d with %d rows, body %q; want %d rows", name, response.Code, rows, firstBodyLine(body), tc.want)
			}
		})
	}
}
