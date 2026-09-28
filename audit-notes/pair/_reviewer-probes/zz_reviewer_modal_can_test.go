package actions_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	viewdefaults "github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/context/ctxAction"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/network/wrapper"
)

// Reviewer probe: an action's Can guards its Callback route only. With
// ModalForm, the modal form's own routes (fill, submit) are registered
// without it, so a user the action refuses can open the form and submit it,
// and the form's Action runs.
func TestReviewerActionCanGuardsItsModalForm(t *testing.T) {
	viewdefaults.RegisterDefaultViews()
	submitted := 0
	definition := form.NewForm[ModalFormUser](nil).
		FEID("refund").
		Schema(components.NewInputResolvable[ModalFormUser, string]("Name")).
		Action(func(ctx *ctxForm.FormSubmit[ModalFormUser]) error {
			submitted++
			return nil
		})
	action := actions.NewActionResolvable[*ctxAction.Action, any]("refund", resolvers.BaseActionResolver, "").
		Can(func(*ctxAction.Action) bool { return false }).
		ModalForm(definition)

	mux := http.NewServeMux()
	action.GetActionable().Execute(wrapper.NewGeneralMux(mux))

	fill := httptest.NewRecorder()
	mux.ServeHTTP(fill, httptest.NewRequest(http.MethodGet, "/refund/modal/form", nil))
	body, _ := io.ReadAll(fill.Body)
	t.Logf("GET /refund/modal/form → %d (%d bytes)", fill.Code, len(body))
	if fill.Code != http.StatusForbidden {
		t.Errorf("a user the action refuses opened its modal form: status %d", fill.Code)
	}

	match := regexp.MustCompile(`name="` + form.StateFieldName + `"[^>]*value="([^"]+)"`).FindSubmatch(body)
	if match == nil {
		match = regexp.MustCompile(`value="([^"]+)"[^>]*name="` + form.StateFieldName + `"`).FindSubmatch(body)
	}
	if match == nil {
		t.Fatalf("no state token in the modal form response (status %d)", fill.Code)
	}
	values := url.Values{form.StateFieldName: {strings.ReplaceAll(string(match[1]), "&#34;", `"`)}, "Name": {"forged"}}
	request := httptest.NewRequest(http.MethodPost, "/refund/modal/form/action?feid=refund", strings.NewReader(values.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.Header.Set("HX-Request", "true")
	for _, cookie := range (&http.Response{Header: fill.Header()}).Cookies() {
		request.AddCookie(cookie)
	}
	submit := httptest.NewRecorder()
	mux.ServeHTTP(submit, request)
	t.Logf("POST /refund/modal/form/action → %d; form Action ran %d time(s)", submit.Code, submitted)
	if submitted != 0 {
		t.Errorf("a user the action refuses submitted its modal form and the form's Action ran (status %d)", submit.Code)
	}
}
