package form_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	viewdefaults "github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/field/layout/repeater"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type rvKeyLine struct {
	Owner string
}

type rvKeyModel struct {
	ID     uint
	Owners []string
	Lines  []rvKeyLine
}

func rvFirstResults(*ctxForm.SelectSearch) ([]collections.Pair[string, string], error) {
	return []collections.Pair[string, string]{{Key: "1", Value: "Alice"}}, nil
}

func rvKnown(_ *ctxForm.Field[rvKeyModel], key string) bool { return key == "1" || key == "7" }

// Reviewer probe: ValidateKey must keep working on a select that is copied:
// a repeater copies its fields for every card, and Multiple clones the select.
func TestReviewerValidateKeySurvivesCopies(t *testing.T) {
	for name, tc := range map[string]struct {
		schema    func() field.IFormFieldResolvable[rvKeyModel]
		submitted url.Values
		touched   string
		saved     func(rows []rvKeyModel) bool
	}{
		"inside a repeater": {
			schema: func() field.IFormFieldResolvable[rvKeyModel] {
				return repeater.NewRepeaterResolvable[rvKeyModel]("Lines").MinCount(1).Schema(
					components.NewSelectResolvable[rvKeyModel, string]("Owner").
						SearchResultsUsing(rvFirstResults).
						ValidateKey(rvKnown),
				)
			},
			submitted: url.Values{"Lines[0].Owner": {"7"}},
			touched:   "Lines[0].Owner",
			saved:     func(rows []rvKeyModel) bool { return len(rows) == 1 && len(rows[0].Lines) == 1 && rows[0].Lines[0].Owner == "7" },
		},
		"ValidateKey then Multiple": {
			schema: func() field.IFormFieldResolvable[rvKeyModel] {
				return components.NewSelectResolvable[rvKeyModel, string]("Owners").
					SearchResultsUsing(rvFirstResults).
					ValidateKey(rvKnown).
					Multiple()
			},
			submitted: url.Values{"Owners": {"7"}},
			touched:   "Owners",
			saved:     func(rows []rvKeyModel) bool { return len(rows) == 1 && len(rows[0].Owners) == 1 && rows[0].Owners[0] == "7" },
		},
	} {
		t.Run(name, func(t *testing.T) {
			configureStatefulForms(t)
			batch.RegisterUserType[rvKeyModel]()
			viewdefaults.RegisterDefaultViews()
			rows := []rvKeyModel{}
			definition := form.NewForm[rvKeyModel](slicedriver.NewSliceDriver(&rows, nil)).
				FEID("keys").
				Operation("create").
				Schema(tc.schema())
			resolvable := form.NewFormResolvable("keys", definition)
			mux := http.NewServeMux()
			form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
			checkpoint, cookies := renderStatefulFormRequest(t, resolvable, httptest.NewRequest(http.MethodGet, "/keys/form", nil))
			request := statefulFormRequest[rvKeyModel](t, http.MethodPost, "/keys/form/action?feid=keys", checkpoint, cookies, "",
				tc.submitted, []string{tc.touched}, nil)
			request.Header.Set("HX-Request", "true")
			request.Header.Set("HX-Current-URL", "/keys/create")
			response := httptest.NewRecorder()
			mux.ServeHTTP(response, request)
			t.Logf("status %d rows %+v", response.Code, rows)
			if !tc.saved(rows) {
				t.Fatalf("a key ValidateKey accepts was not saved: status %d, rows %+v", response.Code, rows)
			}
		})
	}
}
