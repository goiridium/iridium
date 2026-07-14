package form_test

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/form"
)

func submitForm(t *testing.T, definition *form.FormDefinitionResolvable[TestForm]) *httptest.ResponseRecorder {
	t.Helper()

	resolvable := form.NewResolvableForm[TestForm]("reload-action", definition)
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest("POST", "/reload-action/action", strings.NewReader(""))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.Header.Set("HX-Request", "true")
	request.Header.Set("HX-Current-Url", "http://localhost:3333/original")

	_, err := bootstrap.ResolveConcreteWithRequest[*form.FormResolvable[TestForm], *form.FormConcrete, *ctxForm.FormSubmit[TestForm]](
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
	recorder := submitForm(t, form.NewForm[TestForm](driver).
		Action(func(model *TestForm, ctx *ctxForm.FormSubmit[TestForm]) error {
			return nil
		}).
		AfterAction(func(model *TestForm, ctx *ctxForm.FormSubmit[TestForm]) error {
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

	recorder := submitForm(t, form.NewForm[TestForm](driver).
		Action(func(model *TestForm, ctx *ctxForm.FormSubmit[TestForm]) error {
			return nil
		}).
		DisableReloadAfterSubmit())

	if location := recorder.Header().Get("HX-Location"); location != "" {
		t.Fatalf("expected the reload to be disabled, got %q", location)
	}
}

func TestFormActionRedirectTakesPrecedenceOverDefaultReload(t *testing.T) {
	batch.RegisterUserType[TestForm]()

	recorder := submitForm(t, form.NewForm[TestForm](driver).
		Action(func(model *TestForm, ctx *ctxForm.FormSubmit[TestForm]) error {
			ctx.HXRedirectRaw("/next")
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
