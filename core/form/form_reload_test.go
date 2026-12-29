package form_test

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/goiridium/iridium/bootstrap/batch"
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/internal/registry"
)

// submitForm saves the form of a page that has a widget "people".
func submitForm(t *testing.T, definition *form.FormDefinitionResolvable[TestForm]) *httptest.ResponseRecorder {
	t.Helper()

	configureStatefulForms(t)
	resolvable := form.NewFormResolvable[TestForm]("reload-action", definition)
	initial, cookies := renderStatefulForm(t, resolvable, "/reload-action/form")
	recorder := httptest.NewRecorder()
	request := statefulFormRequest[TestForm](t, "POST", "/reload-action/action", initial, cookies, "reload-action", nil, nil, nil)
	request = request.WithContext(context.WithValue(request.Context(), ctxkeys.PageWidgets, map[string]string{"people": "/original/people"}))
	request.Header.Set("HX-Request", "true")
	request.Header.Set("HX-Current-Url", "http://localhost:3333/original")

	_, err := registry.ResolveConcreteWithRequest[*form.FormResolvable[TestForm], *form.FormConcrete, *ctxform.FormSubmit[TestForm]](
		recorder,
		request,
		resolvers.FormResolverAction,
		resolvable,
	)
	if err != nil {
		t.Fatal(err)
	}
	return recorder
}

func submitModalForm(t *testing.T, definition *form.FormDefinitionResolvable[TestForm]) *httptest.ResponseRecorder {
	t.Helper()

	configureStatefulForms(t)
	resolvable := form.NewFormResolvable[TestForm]("reload-modal", definition)
	resolvable.WithModalChrome("Edit record", "")
	initial, cookies := renderStatefulForm(t, resolvable, "/reload-modal/form")
	recorder := httptest.NewRecorder()
	request := statefulFormRequest[TestForm](t, "POST", "/reload-modal/action", initial, cookies, "reload-modal", nil, nil, nil)
	request.Header.Set("HX-Request", "true")
	request.Header.Set("HX-Current-Url", "http://localhost:3333/original")

	_, err := registry.ResolveConcreteWithRequest[*form.FormResolvable[TestForm], *form.FormConcrete, *ctxform.FormSubmit[TestForm]](
		recorder,
		request,
		resolvers.FormResolverAction,
		resolvable,
	)
	if err != nil {
		t.Fatal(err)
	}
	return recorder
}

func TestSuccessfulFormActionReloadsAfterCustomAfterAction(t *testing.T) {
	batch.RegisterUserType[TestForm]()

	afterActionRan := false
	recorder := submitForm(t, form.New[TestForm](driver).
		Action(func(ctx *ctxform.FormSubmit[TestForm]) error {
			return nil
		}).
		AfterAction(func(ctx *ctxform.FormSubmit[TestForm]) error {
			afterActionRan = true
			return nil
		}))

	if !afterActionRan {
		t.Fatal("expected the custom after action callback to run")
	}
	if location := recorder.Header().Get("HX-Location"); !strings.Contains(location, "/original") {
		t.Fatalf("expected the successful action to reload the original page, got %q", location)
	}
}

func TestFormActionCanDisableDefaultReload(t *testing.T) {
	batch.RegisterUserType[TestForm]()

	recorder := submitForm(t, form.New[TestForm](driver).
		Action(func(ctx *ctxform.FormSubmit[TestForm]) error {
			return nil
		}).
		DisableReloadAfterSubmit())

	if location := recorder.Header().Get("HX-Location"); location != "" {
		t.Fatalf("expected the reload to be disabled, got %q", location)
	}
}

// A save reloads the page unless a hook has chosen otherwise, and that starts
// every other form on the page afresh. A hook that refreshes one widget has
// chosen: the page stays.
func TestAHookThatRefreshesAWidgetKeepsThePage(t *testing.T) {
	batch.RegisterUserType[TestForm]()

	recorder := submitForm(t, form.New[TestForm](driver).
		Action(func(ctx *ctxform.FormSubmit[TestForm]) error { return nil }).
		AfterAction(func(ctx *ctxform.FormSubmit[TestForm]) error {
			ctx.RefreshWidget("people")
			return nil
		}))

	if location := recorder.Header().Get("HX-Location"); location != "" {
		t.Errorf("the save reloaded the page: %s", location)
	}
	if triggers := recorder.Header().Get("HX-Trigger"); !strings.Contains(triggers, `"iridium-refresh-widget:/original/people":{}`) {
		t.Errorf("the save doesn't refresh the widget: HX-Trigger %s", triggers)
	}
}

func TestSuccessfulFormActionRendersAcceptedFieldsWhenReloadDisabled(t *testing.T) {
	batch.RegisterUserType[TestForm]()

	definition := form.New[TestForm](driver).
		Schema(fields.NewInput[TestForm]("Name")).
		Action(func(ctx *ctxform.FormSubmit[TestForm]) error { return nil }).
		DisableReloadAfterSubmit()
	resolvable := form.NewFormResolvable[TestForm]("accepted-action", definition)
	initial, cookies := renderStatefulForm(t, resolvable, "/accepted-action/form")
	recorder := httptest.NewRecorder()
	request := statefulFormRequest[TestForm](t, "POST", "/accepted-action/action", initial, cookies, "accepted-action", url.Values{"Name": {"Bob"}}, []string{"Name"}, nil)
	request.Header.Set("HX-Request", "true")
	request.Header.Set("HX-Current-Url", "http://localhost:3333/accepted-action")

	concrete, err := registry.ResolveConcreteWithRequest[*form.FormResolvable[TestForm], *form.FormConcrete, *ctxform.FormSubmit[TestForm]](
		recorder,
		request,
		resolvers.FormResolverAction,
		resolvable,
	)
	if err != nil {
		t.Fatal(err)
	}
	if recorder.Header().Get("HX-Location") != "" {
		t.Fatalf("reload-disabled action should render its accepted response, got HX-Location %q", recorder.Header().Get("HX-Location"))
	}
	if len(concrete.FieldsArr) != 1 || concrete.FieldsArr[0].GetValue()[0] != "Bob" {
		t.Fatalf("expected the accepted action value in the response fields, got %#v", concrete.FieldsArr)
	}
}

func TestSuccessfulModalFormRefreshesTablesWithoutReloadingPageContent(t *testing.T) {
	batch.RegisterUserType[TestForm]()

	recorder := submitModalForm(t, form.New[TestForm](driver).
		Action(func(ctx *ctxform.FormSubmit[TestForm]) error {
			return nil
		}))

	if location := recorder.Header().Get("HX-Location"); location != "" {
		t.Fatalf("modal form should not reload page content, got HX-Location %q", location)
	}
	if reswap := recorder.Header().Get("HX-Reswap"); reswap != "none" {
		t.Fatalf("modal form should suppress its own response swap, got HX-Reswap %q", reswap)
	}
	triggers := recorder.Header().Get("HX-Trigger")
	if !strings.Contains(triggers, `"refresh-table"`) {
		t.Fatalf("expected modal form success to refresh the table, got HX-Trigger %q", triggers)
	}
	var triggerPayload map[string]json.RawMessage
	if err := json.Unmarshal([]byte(triggers), &triggerPayload); err != nil {
		t.Fatalf("expected JSON HX-Trigger payload, got %q: %v", triggers, err)
	}
	var closeDetail map[string]bool
	if err := json.Unmarshal(triggerPayload["iridium:modal-close"], &closeDetail); err != nil {
		t.Fatalf("expected modal-close trigger details, got %q: %v", triggerPayload["iridium:modal-close"], err)
	}
	if !closeDetail["skipUnsaved"] {
		t.Fatal("expected a successful modal form submit to bypass unsaved-change confirmation")
	}
}

func TestSuccessfulModalFormRerenderKeepsModalOpen(t *testing.T) {
	batch.RegisterUserType[TestForm]()

	recorder := submitModalForm(t, form.New[TestForm](driver).
		Action(func(ctx *ctxform.FormSubmit[TestForm]) error {
			return nil
		}).
		RerenderAfterSubmit())

	if location := recorder.Header().Get("HX-Location"); location != "" {
		t.Fatalf("rerendered modal form should not reload the page, got HX-Location %q", location)
	}
	if reswap := recorder.Header().Get("HX-Reswap"); reswap != "" {
		t.Fatalf("rerendered modal form should use the returned form response, got HX-Reswap %q", reswap)
	}
	if triggers := recorder.Header().Get("HX-Trigger"); strings.Contains(triggers, `"iridium:modal-close"`) {
		t.Fatalf("rerendered modal form should remain open, got close trigger %q", triggers)
	}
}

func TestSuccessfulModalFormCanReloadItsParentPage(t *testing.T) {
	batch.RegisterUserType[TestForm]()

	recorder := submitModalForm(t, form.New[TestForm](driver).
		Action(func(ctx *ctxform.FormSubmit[TestForm]) error {
			return nil
		}).
		ReloadModalParentAfterSubmit())

	if location := recorder.Header().Get("HX-Location"); !strings.Contains(location, "/original") {
		t.Fatalf("expected the modal form to reload its parent page, got %q", location)
	}
	if reswap := recorder.Header().Get("HX-Reswap"); reswap != "" {
		t.Fatalf("parent reload should not suppress the navigation response, got HX-Reswap %q", reswap)
	}
	if triggers := recorder.Header().Get("HX-Trigger"); strings.Contains(triggers, `"refresh-table"`) {
		t.Fatalf("parent reload should not request a table refresh, got HX-Trigger %q", triggers)
	}
}

func TestSuccessfulFormCanRerenderSubmittedState(t *testing.T) {
	batch.RegisterUserType[TestForm]()

	definition := form.New[TestForm](driver).
		Schema(fields.NewInput[TestForm]("Name")).
		Action(func(ctx *ctxform.FormSubmit[TestForm]) error {
			return nil
		}).
		RerenderAfterSubmit()
	resolvable := form.NewFormResolvable[TestForm]("rerender-action", definition)
	initial, cookies := renderStatefulForm(t, resolvable, "/rerender-action/form")
	recorder := httptest.NewRecorder()
	request := statefulFormRequest[TestForm](t, "POST", "/rerender-action/action", initial, cookies, "rerender-action", url.Values{"Name": {"Updated"}}, []string{"Name"}, nil)
	request.Header.Set("HX-Request", "true")

	concrete, err := registry.ResolveConcreteWithRequest[*form.FormResolvable[TestForm], *form.FormConcrete, *ctxform.FormSubmit[TestForm]](
		recorder,
		request,
		resolvers.FormResolverAction,
		resolvable,
	)
	if err != nil {
		t.Fatal(err)
	}
	if location := recorder.Header().Get("HX-Location"); location != "" {
		t.Fatalf("rerendered form should not navigate away, got %q", location)
	}
	if len(concrete.FieldsArr) != 1 {
		t.Fatalf("expected the submitted form field to be rerendered, got %d fields", len(concrete.FieldsArr))
	}
	if values := concrete.FieldsArr[0].GetValue(); len(values) != 1 || values[0] != "Updated" {
		t.Fatalf("expected rerendered field to retain submitted value, got %v", values)
	}
	if concrete.StateTokenStr == "" {
		t.Fatal("rerendered form must retain its authenticated checkpoint")
	}
	continued := statefulFormRequest[TestForm](t, "POST", "/rerender-action/action", concrete, cookies, "rerender-action", url.Values{"Name": {"Continued"}}, []string{"Name"}, nil)
	continued.Header.Set("HX-Request", "true")
	next, err := registry.ResolveConcreteWithRequest[*form.FormResolvable[TestForm], *form.FormConcrete, *ctxform.FormSubmit[TestForm]](
		httptest.NewRecorder(), continued, resolvers.FormResolverAction, resolvable,
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(next.FieldsArr) != 1 || next.FieldsArr[0].GetValue()[0] != "Continued" {
		t.Fatal("rerendered checkpoint must support another submission")
	}
}

func TestFormActionRedirectTakesPrecedenceOverDefaultReload(t *testing.T) {
	batch.RegisterUserType[TestForm]()

	recorder := submitForm(t, form.New[TestForm](driver).
		Action(func(ctx *ctxform.FormSubmit[TestForm]) error {
			ctx.RedirectRaw("/next")
			return nil
		}))

	location := recorder.Header().Get("HX-Location")
	if !strings.Contains(location, "/next") {
		t.Fatalf("expected the explicit redirect to be preserved, got %q", location)
	}
	if strings.Contains(location, "/original") {
		t.Fatalf("expected the default reload not to overwrite the redirect, got %q", location)
	}
}
