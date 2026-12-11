package form_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/goiridium/iridium/bootstrap/batch"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/context/ctxrules"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/rules"
	"github.com/goiridium/iridium/network/wrapper"
)

type ruleRequestKey struct{}

// A rule reaches the request it validates through ctxrules.Context: the form
// engine's rule context knows its request.
func TestRulesReachTheRequestsContext(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[haltEditModel]()
	viewdefaults.RegisterDefaultViews()
	rows := []haltEditModel{{ID: 1, Name: "stored"}}
	var seen []any
	definition := form.New[haltEditModel](slicedriver.New(&rows, nil)).
		ID("rule-context").Operation("edit").
		Schema(fields.NewInput[haltEditModel]("Name").Rules(&rules.Rule{
			ValidationCallback: func(ctx ctxrules.ICtxRule, _ []string) error {
				seen = append(seen, ctxrules.Context(ctx).Value(ruleRequestKey{}))
				return nil
			},
		}))
	resolvable := form.NewFormResolvable("rule-context/{id}", definition)
	mux := http.NewServeMux()
	form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
	initial := httptest.NewRequest(http.MethodGet, "/rule-context/1/form", nil)
	initial.SetPathValue("id", "1")
	checkpoint, cookies := renderStatefulFormRequest(t, resolvable, initial)
	request := statefulFormRequest[haltEditModel](t, http.MethodPost, "/rule-context/1/form/action?feid=rule-context", checkpoint, cookies, "",
		url.Values{"Name": {"submitted"}}, []string{"Name"}, nil)
	request.Header.Set("HX-Request", "true")
	request = request.WithContext(context.WithValue(request.Context(), ruleRequestKey{}, "the submit's"))
	seen = nil
	mux.ServeHTTP(httptest.NewRecorder(), request)
	if len(seen) == 0 {
		t.Fatal("the rule didn't run on the submit")
	}
	for _, value := range seen {
		if value != "the submit's" {
			t.Fatalf("the rule saw %v in its request context, want the submit's value", seen)
		}
	}
}
