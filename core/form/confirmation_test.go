package form_test

import (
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

func TestFormLiveConfirmationCanUseSubmittedFieldState(t *testing.T) {
	batch.RegisterUserType[TestForm]()

	definition := form.NewForm[TestForm](driver).
		Schema(components.NewInputResolvable[TestForm, string]("name").Live()).
		RequiresConfirmationFn(func(ctx *ctxForm.FormSubmit[TestForm]) bool {
			return ctx.Data.Get("name") == "confirm"
		})
	resolvable := form.NewResolvableForm[TestForm]("confirmation-live", definition)

	concrete := resolveLiveForm(t, resolvable, "name=confirm")
	if !concrete.RequiresConfirmationBool {
		t.Fatal("expected submitted field state to enable confirmation")
	}

	concrete = resolveLiveForm(t, resolvable, "name=skip")
	if concrete.RequiresConfirmationBool {
		t.Fatal("expected submitted field state to disable confirmation")
	}
}

func TestFormActionConfirmationCanUseSubmittedFieldState(t *testing.T) {
	batch.RegisterUserType[TestForm]()

	var captured string
	definition := form.NewForm[TestForm](driver).
		RequiresConfirmationFn(func(ctx *ctxForm.FormSubmit[TestForm]) bool {
			captured = ctx.Data.Get("name")
			return false
		}).
		Action(func(model *TestForm, ctx *ctxForm.FormSubmit[TestForm]) error {
			return nil
		})
	resolvable := form.NewResolvableForm[TestForm]("confirmation-action", definition)

	req := httptest.NewRequest("POST", "/confirmation-action/action", strings.NewReader("name=confirm"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	_, err := bootstrap.ResolveConcreteWithRequest[*form.FormResolvable[TestForm], *form.FormConcrete, *ctxForm.FormSubmit[TestForm]](
		httptest.NewRecorder(),
		req,
		resolvers.FormResolverAction,
		resolvable,
	)
	if err != nil {
		t.Fatal(err)
	}
	if captured != "confirm" {
		t.Fatalf("expected action confirmation callback to see submitted value, got %q", captured)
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
