package form_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form"
)

func TestFormConfirmationDefaults(t *testing.T) {
	batch.RegisterUserType[TestForm]()

	f := form.NewForm[TestForm](driver).RequiresConfirmation()
	concrete := f.Resolve(basicEmptyCtx())

	if !concrete.RequiresConfirmationBool {
		t.Fatal("expected confirmation to be required")
	}
	if concrete.ConfirmationTitleStr == "" {
		t.Fatal("expected confirmation title to fall back to a default")
	}
	if concrete.ConfirmationMessageStr == "" {
		t.Fatal("expected confirmation message to fall back to a default")
	}
}

func TestFormConfirmationCopyKeepsFooterState(t *testing.T) {
	batch.RegisterUserType[TestForm]()

	copied := form.NewForm[TestForm](driver).
		HideFooter().
		RequiresConfirmation().
		Copy()

	concrete := copied.Resolve(basicEmptyCtx())
	if !concrete.HideFooterBool {
		t.Fatal("expected copied form to keep hide footer state")
	}
	if !concrete.RequiresConfirmationBool {
		t.Fatal("expected copied form to keep confirmation state")
	}
}

func TestFormActionConfirmationCanUseSubmittedFieldState(t *testing.T) {
	batch.RegisterUserType[TestForm]()

	actionCalls := 0
	definition := form.NewForm[TestForm](driver).
		Schema(components.NewInputResolvable[TestForm, string]("name").Required()).
		RequiresConfirmationFn(func(ctx *ctxForm.FormSubmit[TestForm]) bool {
			return ctx.Data.Get("name") == "confirm"
		}).
		ConfirmationMessageFn(func(ctx *ctxForm.FormSubmit[TestForm]) string {
			return "Submit " + ctx.Data.Get("name") + "?"
		}).
		Action(func(model *TestForm, ctx *ctxForm.FormSubmit[TestForm]) error {
			actionCalls++
			return nil
		})
	resolvable := form.NewResolvableForm[TestForm]("confirmation-action", definition)

	recorder := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/confirmation-action/action", strings.NewReader("name=confirm"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	_, err := bootstrap.ResolveConcreteWithRequest[*form.FormResolvable[TestForm], *form.FormConcrete, *ctxForm.FormSubmit[TestForm]](
		recorder,
		req,
		resolvers.FormResolverAction,
		resolvable,
	)
	if err != nil {
		t.Fatal(err)
	}
	if actionCalls != 0 {
		t.Fatal("preflight must not execute the form action")
	}
	if recorder.Header().Get("HX-Reswap") != "none" {
		t.Fatal("preflight should suppress the form swap")
	}

	var triggers map[string]struct {
		Message string `json:"message"`
	}
	if err := json.Unmarshal([]byte(recorder.Header().Get("HX-Trigger")), &triggers); err != nil {
		t.Fatal(err)
	}
	if triggers["iridium:form-confirmation"].Message != "Submit confirm?" {
		t.Fatalf("unexpected confirmation trigger: %q", recorder.Header().Get("HX-Trigger"))
	}

	confirmedReq := httptest.NewRequest("POST", "/confirmation-action/action", strings.NewReader("name=confirm&_iridium_confirmation=confirmed"))
	confirmedReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	_, err = bootstrap.ResolveConcreteWithRequest[*form.FormResolvable[TestForm], *form.FormConcrete, *ctxForm.FormSubmit[TestForm]](
		httptest.NewRecorder(),
		confirmedReq,
		resolvers.FormResolverAction,
		resolvable,
	)
	if err != nil {
		t.Fatal(err)
	}
	if actionCalls != 1 {
		t.Fatalf("expected one action call after confirmation, got %d", actionCalls)
	}
}

func TestFormConfirmationPreflightDoesNotTriggerWhenValidationFails(t *testing.T) {
	batch.RegisterUserType[TestForm]()

	actionCalls := 0
	definition := form.NewForm[TestForm](driver).
		Schema(components.NewInputResolvable[TestForm, string]("name").Required()).
		RequiresConfirmation().
		Action(func(model *TestForm, ctx *ctxForm.FormSubmit[TestForm]) error {
			actionCalls++
			return nil
		})
	resolvable := form.NewResolvableForm[TestForm]("confirmation-validation", definition)

	recorder := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/confirmation-validation/action", strings.NewReader("name="))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	_, err := bootstrap.ResolveConcreteWithRequest[*form.FormResolvable[TestForm], *form.FormConcrete, *ctxForm.FormSubmit[TestForm]](
		recorder,
		req,
		resolvers.FormResolverAction,
		resolvable,
	)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(recorder.Header().Get("HX-Trigger"), "iridium:form-confirmation") {
		t.Fatal("invalid forms must not open the confirmation dialog")
	}
	if recorder.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected validation status %d, got %d", http.StatusUnprocessableEntity, recorder.Code)
	}

	confirmedRecorder := httptest.NewRecorder()
	confirmedReq := httptest.NewRequest("POST", "/confirmation-validation/action", strings.NewReader("name=&_iridium_confirmation=confirmed"))
	confirmedReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	_, err = bootstrap.ResolveConcreteWithRequest[*form.FormResolvable[TestForm], *form.FormConcrete, *ctxForm.FormSubmit[TestForm]](
		confirmedRecorder,
		confirmedReq,
		resolvers.FormResolverAction,
		resolvable,
	)
	if err != nil {
		t.Fatal(err)
	}
	if confirmedRecorder.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected confirmed validation status %d, got %d", http.StatusUnprocessableEntity, confirmedRecorder.Code)
	}
	if actionCalls != 0 {
		t.Fatal("a forged confirmation marker must not bypass validation")
	}
}

func TestFormLiveValidationUsesValidationStatus(t *testing.T) {
	batch.RegisterUserType[TestForm]()

	definition := form.NewForm[TestForm](driver).
		Schema(components.NewInputResolvable[TestForm, string]("name").Live().Required())
	resolvable := form.NewResolvableForm[TestForm]("validation-live", definition)

	recorder := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/validation-live/live", strings.NewReader("name="))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Hx-Trigger-Name", "name")

	_, err := bootstrap.ResolveConcreteWithRequest[*form.FormResolvable[TestForm], *form.FormConcrete, *ctxForm.FormSubmit[TestForm]](
		recorder,
		req,
		resolvers.FormResolverLive,
		resolvable,
	)
	if err != nil {
		t.Fatal(err)
	}
	if recorder.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected validation status %d, got %d", http.StatusUnprocessableEntity, recorder.Code)
	}
	if recorder.Header().Get("X-Iridium-Validation") != "true" {
		t.Fatal("expected validation response header")
	}
}

func TestFormActionValidationDoesNotCloseModal(t *testing.T) {
	batch.RegisterUserType[TestForm]()

	definition := form.NewForm[TestForm](driver).
		Schema(components.NewInputResolvable[TestForm, string]("name").Required()).
		Action(func(model *TestForm, ctx *ctxForm.FormSubmit[TestForm]) error {
			return nil
		})
	resolvable := form.NewResolvableForm[TestForm]("validation-action", definition)

	recorder := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/validation-action/action", strings.NewReader("name="))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	_, err := bootstrap.ResolveConcreteWithRequest[*form.FormResolvable[TestForm], *form.FormConcrete, *ctxForm.FormSubmit[TestForm]](
		recorder,
		req,
		resolvers.FormResolverAction,
		resolvable,
	)
	if err != nil {
		t.Fatal(err)
	}
	if recorder.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected validation status %d, got %d", http.StatusUnprocessableEntity, recorder.Code)
	}
	if recorder.Header().Get("X-Iridium-Validation") != "true" {
		t.Fatal("expected validation response header")
	}
	if strings.Contains(recorder.Header().Get("HX-Trigger"), "iridium:modal-close") {
		t.Fatal("validation response should not close the modal")
	}
}

func resolveLiveForm(t *testing.T, resolvable *form.FormResolvable[TestForm], body string) *form.FormConcrete {
	t.Helper()

	req := httptest.NewRequest("POST", "/confirmation-live/live", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Hx-Trigger-Name", "name")

	concrete, err := bootstrap.ResolveConcreteWithRequest[*form.FormResolvable[TestForm], *form.FormConcrete, *ctxForm.FormSubmit[TestForm]](
		httptest.NewRecorder(),
		req,
		resolvers.FormResolverLive,
		resolvable,
	)
	if err != nil {
		t.Fatal(err)
	}
	return concrete
}
