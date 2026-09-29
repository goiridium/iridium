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
	"github.com/iridiumgo/iridium/core/action/traits"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxAction"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	"github.com/iridiumgo/iridium/core/context/ctxTable"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/table"
	tableAction "github.com/iridiumgo/iridium/core/table/action"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type refundOrder struct {
	ID   uint
	Note string
}

func (o refundOrder) GetID() uint { return o.ID }

func serveActionRoutes(actionable *traits.Actionable) *http.ServeMux {
	mux := http.NewServeMux()
	actionable.Execute(wrapper.NewGeneralMux(mux))
	return mux
}

func serve(mux http.Handler, method, target string, body url.Values) *httptest.ResponseRecorder {
	var reader io.Reader
	if body != nil {
		reader = strings.NewReader(body.Encode())
	}
	request := httptest.NewRequest(method, target, reader)
	if body != nil {
		request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	request.Header.Set("HX-Request", "true")
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	return response
}

var modalStatePattern = regexp.MustCompile(`name="` + form.StateFieldName + `"[^>]*value="([^"]+)"|value="([^"]+)"[^>]*name="` + form.StateFieldName + `"`)

// submitModalForm opens a modal form and submits it the way the browser does,
// with the state token and cookies from the opened form.
func submitModalForm(t *testing.T, mux http.Handler, formRoute string) *httptest.ResponseRecorder {
	t.Helper()
	fill := httptest.NewRecorder()
	mux.ServeHTTP(fill, httptest.NewRequest(http.MethodGet, formRoute, nil))
	if fill.Code != http.StatusOK {
		t.Fatalf("GET %s: status %d, want 200", formRoute, fill.Code)
	}
	match := modalStatePattern.FindStringSubmatch(fill.Body.String())
	if match == nil {
		t.Fatalf("GET %s: no form state token in the response", formRoute)
	}
	token := match[1] + match[2]
	values := url.Values{form.StateFieldName: {strings.ReplaceAll(token, "&#34;", `"`)}, "Name": {"refund"}}
	request := httptest.NewRequest(http.MethodPost, formRoute+"/action?feid=refund", strings.NewReader(values.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.Header.Set("HX-Request", "true")
	for _, cookie := range (&http.Response{Header: fill.Header()}).Cookies() {
		request.AddCookie(cookie)
	}
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	return response
}

func TestActionCanGuardsEveryModalFormRoute(t *testing.T) {
	viewdefaults.RegisterDefaultViews()
	allowed := false
	submitted := 0
	definition := form.NewForm[ModalFormUser](nil).
		FEID("refund").
		Schema(components.NewInputResolvable[ModalFormUser, string]("Name")).
		Action(func(*ctxForm.FormSubmit[ModalFormUser]) error {
			submitted++
			return nil
		})
	action := actions.NewActionResolvable[*ctxAction.Action, any]("refund", resolvers.BaseActionResolver, "").
		Can(func(*ctxAction.Action) bool { return allowed }).
		ModalForm(definition)
	mux := serveActionRoutes(action.GetActionable())

	for _, route := range []struct{ method, target string }{
		{http.MethodGet, "/refund/modal/form"},
		{http.MethodPost, "/refund/modal/form"},
		{http.MethodPost, "/refund/modal/form/live"},
		{http.MethodPost, "/refund/modal/form/action"},
		{http.MethodGet, "/refund/modal/form/upload"},
		{http.MethodPost, "/refund/modal/form/upload"},
	} {
		if response := serve(mux, route.method, route.target, url.Values{"Name": {"forged"}}); response.Code != http.StatusForbidden {
			t.Errorf("%s %s for a user Can refuses: status %d, want 403", route.method, route.target, response.Code)
		}
	}

	// A token from a moment the user was allowed doesn't let them submit
	// once Can refuses them.
	allowed = true
	fill := httptest.NewRecorder()
	mux.ServeHTTP(fill, httptest.NewRequest(http.MethodGet, "/refund/modal/form", nil))
	match := modalStatePattern.FindStringSubmatch(fill.Body.String())
	if fill.Code != http.StatusOK || match == nil {
		t.Fatalf("GET /refund/modal/form for an allowed user: status %d, state token found %v", fill.Code, match != nil)
	}
	allowed = false
	values := url.Values{form.StateFieldName: {strings.ReplaceAll(match[1]+match[2], "&#34;", `"`)}, "Name": {"forged"}}
	request := httptest.NewRequest(http.MethodPost, "/refund/modal/form/action?feid=refund", strings.NewReader(values.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for _, cookie := range (&http.Response{Header: fill.Header()}).Cookies() {
		request.AddCookie(cookie)
	}
	refused := httptest.NewRecorder()
	mux.ServeHTTP(refused, request)
	if refused.Code != http.StatusForbidden || submitted != 0 {
		t.Fatalf("submit for a user Can refuses: status %d, form Action ran %d time(s); want 403 and none", refused.Code, submitted)
	}

	allowed = true
	if response := submitModalForm(t, mux, "/refund/modal/form"); response.Code != http.StatusOK || submitted != 1 {
		t.Fatalf("submit for an allowed user: status %d, form Action ran %d time(s); want 200 and once", response.Code, submitted)
	}
}

func TestHiddenOrDisabledActionRefusesItsRoutes(t *testing.T) {
	viewdefaults.RegisterDefaultViews()
	type configure func(*actions.ActionResolvable[*ctxAction.Action, *ctxAction.Action, any])
	visible := false
	cases := []struct {
		name   string
		set    configure
		status int
	}{
		{"Hidden", func(a *actions.ActionResolvable[*ctxAction.Action, *ctxAction.Action, any]) { a.Hidden() }, http.StatusForbidden},
		{"HiddenFn", func(a *actions.ActionResolvable[*ctxAction.Action, *ctxAction.Action, any]) {
			a.HiddenFn(func(*ctxAction.Action) bool { return !visible })
		}, http.StatusForbidden},
		{"Disabled", func(a *actions.ActionResolvable[*ctxAction.Action, *ctxAction.Action, any]) { a.Disabled() }, http.StatusForbidden},
		{"DisabledFn", func(a *actions.ActionResolvable[*ctxAction.Action, *ctxAction.Action, any]) {
			a.DisabledFn(func(*ctxAction.Action) bool { return !visible })
		}, http.StatusForbidden},
		{"HiddenFn false", func(a *actions.ActionResolvable[*ctxAction.Action, *ctxAction.Action, any]) {
			a.HiddenFn(func(*ctxAction.Action) bool { return false })
		}, http.StatusOK},
		{"DisabledFn false", func(a *actions.ActionResolvable[*ctxAction.Action, *ctxAction.Action, any]) {
			a.DisabledFn(func(*ctxAction.Action) bool { return false })
		}, http.StatusOK},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			called := false
			callback := actions.NewActionResolvable[*ctxAction.Action, any]("archive", resolvers.BaseActionResolver, "").
				Callback(func(*ctxAction.Action) error {
					called = true
					return nil
				})
			c.set(callback)
			response := serve(serveActionRoutes(callback.GetActionable()), http.MethodPost, "/archive", nil)
			if response.Code != c.status || called != (c.status == http.StatusOK) {
				t.Errorf("POST callback route: status %d, callback ran %v; want %d", response.Code, called, c.status)
			}

			modal := actions.NewActionResolvable[*ctxAction.Action, any]("refund", resolvers.BaseActionResolver, "").
				ModalForm(form.NewForm[ModalFormUser](nil).Schema(components.NewInputResolvable[ModalFormUser, string]("Name")))
			c.set(modal)
			modalMux := serveActionRoutes(modal.GetActionable())
			for _, route := range []struct{ method, target string }{
				{http.MethodGet, "/refund/modal/form"},
				{http.MethodPost, "/refund/modal/form/action"},
			} {
				response := serve(modalMux, route.method, route.target, url.Values{"Name": {"x"}})
				if (response.Code == http.StatusForbidden) != (c.status == http.StatusForbidden) {
					t.Errorf("%s %s: status %d, want refused=%v", route.method, route.target, response.Code, c.status == http.StatusForbidden)
				}
			}
		})
	}
}

// A field's own actions inside the modal form (a select's search, a nested
// form) are part of the action and answer to its Can too.
func TestModalFormFieldActionsAnswerToTheActionsCan(t *testing.T) {
	allowed := false
	fieldActions := traits.NewActionable()
	fieldActions.Register("actions/search/Name", func(route string, mux wrapper.IMux) {
		mux.HandleFunc(http.MethodPost+" "+route, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		})
	})
	action := actions.NewActionResolvable[*ctxAction.Action, any]("refund", resolvers.BaseActionResolver, "").
		Can(func(*ctxAction.Action) bool { return allowed }).
		ModalForm(fakeModalFormDefinition{registerable: &routedRegisterable{actions: fieldActions}})
	mux := serveActionRoutes(action.GetActionable())

	for _, route := range []string{"/refund/modal/actions/search/Name", "/refund/modal/form"} {
		if response := serve(mux, http.MethodPost, route, nil); response.Code != http.StatusForbidden {
			t.Errorf("POST %s for a user Can refuses: status %d, want 403", route, response.Code)
		}
	}
	allowed = true
	for _, route := range []string{"/refund/modal/actions/search/Name", "/refund/modal/form"} {
		if response := serve(mux, http.MethodPost, route, nil); response.Code != http.StatusNoContent {
			t.Errorf("POST %s for an allowed user: status %d, want 204", route, response.Code)
		}
	}
}

// A row action's Can sees the row the modal was opened for, so it can refuse
// one record and allow another.
func TestRowActionModalFormChecksCanAgainstTheRecord(t *testing.T) {
	viewdefaults.RegisterDefaultViews()
	orders := []refundOrder{{ID: 1, Note: "open"}, {ID: 2, Note: "locked"}}
	orderDriver := slicedriver.NewSliceDriver(&orders, nil)
	action := tableAction.NewRowActionResolvable[refundOrder]("refund", orderDriver).
		Can(func(ctx *ctxTable.TableRowAction[refundOrder]) bool {
			return ctx.Model != nil && ctx.Model.Note != "locked"
		}).
		ModalForm(form.NewForm[refundOrder](orderDriver).Schema(components.NewInputResolvable[refundOrder, string]("Note")))
	mux := serveActionRoutes(action.GetActionable())

	if response := serve(mux, http.MethodGet, "/table/actions/1/refund/modal/form", nil); response.Code != http.StatusOK {
		t.Errorf("open the modal for a record Can allows: status %d, want 200", response.Code)
	}
	if response := serve(mux, http.MethodGet, "/table/actions/2/refund/modal/form", nil); response.Code != http.StatusForbidden {
		t.Errorf("open the modal for a record Can refuses: status %d, want 403", response.Code)
	}
	if response := serve(mux, http.MethodPost, "/table/actions/2/refund/modal/form/action", url.Values{"Note": {"x"}}); response.Code != http.StatusForbidden {
		t.Errorf("submit the modal for a record Can refuses: status %d, want 403", response.Code)
	}
	if response := serve(mux, http.MethodGet, "/table/actions/9/refund/modal/form", nil); response.Code != http.StatusNotFound {
		t.Errorf("open the modal for a missing record: status %d, want 404", response.Code)
	}
}

// A table's ClickModalForm has no Can of its own and keeps opening its form.
func TestTableClickModalFormStillOpens(t *testing.T) {
	viewdefaults.RegisterDefaultViews()
	orders := []refundOrder{{ID: 1, Note: "open"}}
	orderDriver := slicedriver.NewSliceDriver(&orders, nil)
	definition := table.NewTable[refundOrder](orderDriver).
		ClickModalForm(form.NewForm[refundOrder](orderDriver).Schema(components.NewInputResolvable[refundOrder, string]("Note")))
	mux := serveActionRoutes(definition.Actionable)
	if response := serve(mux, http.MethodGet, "/table/actions/1/row-click/modal/form", nil); response.Code != http.StatusOK {
		t.Fatalf("open a row-click modal: status %d, want 200", response.Code)
	}
}

// A bulk action's HiddenFn takes the table context its button renders with;
// its callback route builds that context from the bulk request to check it.
func TestBulkActionHiddenFnRefusesItsCallback(t *testing.T) {
	orders := []refundOrder{{ID: 1, Note: "open"}}
	orderDriver := slicedriver.NewSliceDriver(&orders, nil)
	for _, hidden := range []bool{true, false} {
		called := false
		action := tableAction.NewBulkActionResolvable[refundOrder]("archive", orderDriver).
			HiddenFn(func(ctx *ctxTable.Table[refundOrder]) bool { return ctx != nil && hidden }).
			Callback(func(*ctxTable.TableBulkAction[refundOrder]) error {
				called = true
				return nil
			})
		response := serve(serveActionRoutes(action.GetActionable()), http.MethodPost, "/table/bulk-actions/archive", url.Values{"ids": {"1"}})
		wantStatus := http.StatusOK
		if hidden {
			wantStatus = http.StatusForbidden
		}
		if response.Code != wantStatus || called == hidden {
			t.Errorf("hidden=%v: status %d, callback ran %v; want %d", hidden, response.Code, called, wantStatus)
		}
	}
}

// A bulk action never runs with nothing selected: its callback would act on
// "the selection", and a driver scoped to a tenant once deleted the whole
// scope when asked to delete an empty list.
func TestBulkActionRefusesAnEmptySelection(t *testing.T) {
	orders := []refundOrder{{ID: 1, Note: "open"}}
	orderDriver := slicedriver.NewSliceDriver(&orders, nil)
	called := false
	action := tableAction.NewBulkActionResolvable[refundOrder]("delete-selected", orderDriver).
		Callback(func(*ctxTable.TableBulkAction[refundOrder]) error {
			called = true
			return nil
		})
	mux := serveActionRoutes(action.GetActionable())
	for _, body := range []url.Values{{}, {"ids": {""}}, {"ids": {" , "}}} {
		response := serve(mux, http.MethodPost, "/table/bulk-actions/delete-selected", body)
		if response.Code != http.StatusBadRequest || called {
			t.Fatalf("bulk action with ids %q: status %d, callback ran %v; want 400 and not run", body["ids"], response.Code, called)
		}
	}
	if response := serve(mux, http.MethodPost, "/table/bulk-actions/delete-selected", url.Values{"ids": {"1"}}); response.Code != http.StatusOK || !called {
		t.Fatalf("bulk action with a selection: status %d, callback ran %v; want 200 and run", response.Code, called)
	}
}

func TestHiddenMenuActionRefusesItsCallback(t *testing.T) {
	called := false
	action := actions.NewMenuActionResolvable[*ctxPanel.PanelMenu, any]("Sign out everywhere").
		HiddenFn(func(*ctxPanel.PanelMenu) bool { return true }).
		Callback(func(*ctxPanel.PanelMenu) error {
			called = true
			return nil
		})
	response := serve(serveActionRoutes(action.GetActionable()), http.MethodPost, "/menu-actions/sign-out-everywhere", nil)
	if response.Code != http.StatusForbidden || called {
		t.Fatalf("hidden menu action: status %d, callback ran %v; want 403 and not run", response.Code, called)
	}
}

type menuActionAccount struct {
	ID uint
}

// A panel menu action is generic in its model, but its context factory and
// button resolver were registered for the any model only, so one over another
// model could not render (a panic) and its route answered 500 on every click.
func TestPanelMenuActionOverAModelRendersAndRunsItsCallback(t *testing.T) {
	called := false
	action := actions.NewMenuActionResolvable[*ctxPanel.PanelMenu, menuActionAccount]("Switch account").
		Callback(func(*ctxPanel.PanelMenu) error {
			called = true
			return nil
		})
	response := serve(serveActionRoutes(action.GetActionable()), http.MethodPost, "/menu-actions/switch-account", nil)
	if response.Code != http.StatusOK || !called {
		t.Errorf("status %d, body %q, callback ran %v; want 200 and run", response.Code, strings.TrimSpace(response.Body.String()), called)
	}

	func() {
		defer func() {
			if recovered := recover(); recovered != nil {
				t.Fatalf("rendering the menu action panicked: %v", recovered)
			}
		}()
		request := httptest.NewRequest(http.MethodGet, "/", nil)
		concrete := action.Resolve(&ctxPanel.PanelMenu{Context: context.NewContext(request, httptest.NewRecorder())})
		if concrete == nil || concrete.GetButtonBlock().GetLabel() != "Switch account" {
			t.Fatalf("rendered %+v, want the menu action's button", concrete)
		}
	}()
}

// routedRegisterable is a modal form stand-in with one route of its own and
// the field actions it is given.
type routedRegisterable struct {
	slug    string
	actions *traits.Actionable
}

func (r *routedRegisterable) RegisterRoutes(mux wrapper.IMux) {
	mux.HandleFunc(http.MethodPost+" "+r.slug+"/form", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
}
func (r *routedRegisterable) SetSlug(slug string)               { r.slug = slug }
func (r *routedRegisterable) GetActionable() *traits.Actionable { return r.actions }
