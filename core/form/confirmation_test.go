package form_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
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
	configureStatefulForms(t)
	batch.RegisterUserType[TestForm]()

	actionCalls := 0
	definition := form.NewForm[TestForm](driver).
		Schema(components.NewInputResolvable[TestForm, string]("name").Required()).
		RequiresConfirmationFn(func(ctx *ctxForm.FormSubmit[TestForm]) bool {
			return ctx.FormValues().Get("name") == "confirm"
		}).
		ConfirmationMessageFn(func(ctx *ctxForm.FormSubmit[TestForm]) string {
			return "Submit " + ctx.FormValues().Get("name") + "?"
		}).
		Action(func(ctx *ctxForm.FormSubmit[TestForm]) error {
			actionCalls++
			return nil
		})
	resolvable := form.NewFormResolvable[TestForm]("confirmation-action", definition)

	recorder := httptest.NewRecorder()
	initial, cookies := renderStatefulForm(t, resolvable, "/confirmation-action/form")
	req := statefulFormRequest[TestForm](t, "POST", "/confirmation-action/action", initial, cookies, "confirmation-preflight", url.Values{"name": {"confirm"}}, []string{"name"}, nil)

	concrete, err := bootstrap.ResolveConcreteWithRequest[*form.FormResolvable[TestForm], *form.FormConcrete, *ctxForm.FormSubmit[TestForm]](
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

	confirmedReq := statefulFormRequest[TestForm](t, "POST", "/confirmation-action/action", concrete, cookies, "confirmation-submit", url.Values{"name": {"confirm"}}, []string{"name"}, url.Values{"_iridium_confirmation": {"confirmed"}})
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
	configureStatefulForms(t)
	batch.RegisterUserType[TestForm]()

	actionCalls := 0
	definition := form.NewForm[TestForm](driver).
		Schema(components.NewInputResolvable[TestForm, string]("name").Required()).
		RequiresConfirmation().
		Action(func(ctx *ctxForm.FormSubmit[TestForm]) error {
			actionCalls++
			return nil
		})
	resolvable := form.NewFormResolvable[TestForm]("confirmation-validation", definition)

	initial, cookies := renderStatefulForm(t, resolvable, "/confirmation-validation/form")
	recorder := httptest.NewRecorder()
	req := statefulFormRequest[TestForm](t, "POST", "/confirmation-validation/action", initial, cookies, "confirmation-invalid", url.Values{"name": {""}}, []string{"name"}, nil)
	concrete, err := bootstrap.ResolveConcreteWithRequest[*form.FormResolvable[TestForm], *form.FormConcrete, *ctxForm.FormSubmit[TestForm]](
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
	confirmedReq := statefulFormRequest[TestForm](t, "POST", "/confirmation-validation/action", concrete, cookies, "confirmation-invalid-confirmed", url.Values{"name": {""}}, []string{"name"}, url.Values{"_iridium_confirmation": {"confirmed"}})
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
	configureStatefulForms(t)
	batch.RegisterUserType[TestForm]()

	definition := form.NewForm[TestForm](driver).
		Schema(components.NewInputResolvable[TestForm, string]("name").Live().Required())
	resolvable := form.NewFormResolvable[TestForm]("validation-live", definition)

	initial, cookies := renderStatefulForm(t, resolvable, "/validation-live/form")
	recorder := httptest.NewRecorder()
	req := statefulFormRequest[TestForm](t, "POST", "/validation-live/live", initial, cookies, "live-invalid", url.Values{"name": {""}}, []string{"name"}, nil)
	req.Header.Set("X-Iridium-Field", "name")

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

func TestFormLiveValidationRetainsRejectedInput(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[TestForm]()

	definition := form.NewForm[TestForm](driver).
		Schema(components.NewInputResolvable[TestForm, string]("name").
			Live().
			ValidateFn(func(ctx *ctxForm.Field[TestForm]) error {
				if ctx.FormValues().Get("name") == "bb" {
					return errors.New("name is not allowed")
				}
				return nil
			}))
	resolvable := form.NewFormResolvable[TestForm]("validation-live-retains-input", definition)

	initial, cookies := renderStatefulForm(t, resolvable, "/validation-live-retains-input/form")
	recorder := httptest.NewRecorder()
	req := statefulFormRequest[TestForm](t, "POST", "/validation-live-retains-input/live", initial, cookies, "live-invalid-retains-input", url.Values{"name": {"bb"}}, []string{"name"}, nil)
	req.Header.Set("X-Iridium-Field", "name")

	concrete, err := bootstrap.ResolveConcreteWithRequest[*form.FormResolvable[TestForm], *form.FormConcrete, *ctxForm.FormSubmit[TestForm]](
		recorder,
		req,
		resolvers.FormResolverLive,
		resolvable,
	)
	if err != nil {
		t.Fatal(err)
	}
	if got := concrete.FieldsArr[0].GetValue(); len(got) != 1 || got[0] != "bb" {
		t.Fatalf("expected rejected live input to remain in the rendered field, got %#v", got)
	}
	if len(concrete.FieldsArr[0].GetValidationMessages()) == 0 {
		t.Fatal("expected the rejected live input to retain its validation message")
	}
}

func TestFormActionValidationDoesNotCloseModal(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[TestForm]()

	definition := form.NewForm[TestForm](driver).
		Schema(components.NewInputResolvable[TestForm, string]("name").Required()).
		Action(func(ctx *ctxForm.FormSubmit[TestForm]) error {
			return nil
		})
	resolvable := form.NewFormResolvable[TestForm]("validation-action", definition)

	initial, cookies := renderStatefulForm(t, resolvable, "/validation-action/form")
	recorder := httptest.NewRecorder()
	req := statefulFormRequest[TestForm](t, "POST", "/validation-action/action", initial, cookies, "action-invalid", url.Values{"name": {""}}, []string{"name"}, nil)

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
	req.Header.Set("X-Iridium-Field", "name")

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
