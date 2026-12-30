package form_test

import (
	"context"
	"io"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/context/ctxform"
	coreform "github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/iridium/id"
	formview "github.com/goiridium/iridium/view/core/form"
)

func TestSubmitButtonLabelAndTooltip(t *testing.T) {
	var output strings.Builder
	component := formview.NewForm(&coreform.FormConcrete{
		FEIDable:          id.StaticFEIDable("submit-form"),
		SubmitVisibleBool: true,
		SubmitLabelStr:    "Save changes",
		SubmitTooltipStr:  "Saves the current schedule",
	})

	if err := component.Component().Render(context.Background(), &output); err != nil {
		t.Fatalf("render form: %v", err)
	}

	html := output.String()
	for _, expected := range []string{
		"Save changes",
		"Saves the current schedule",
		`type="submit"`,
		"ir-form-submit-tooltip",
	} {
		if !strings.Contains(html, expected) {
			t.Errorf("expected rendered form to contain %q", expected)
		}
	}
	if strings.Contains(html, `hx-disinherit=`) {
		t.Error("htmx 4 must not render the removed hx-disinherit attribute")
	}
}

func TestSubmitButtonConfiguration(t *testing.T) {
	form := (&coreform.FormDefinitionResolvable[struct{}]{}).
		SubmitLabel("Save changes").
		SubmitTooltip("Saves the current schedule")

	if got := form.SubmitLabelStr.GetStatic(); got != "Save changes" {
		t.Errorf("expected submit label to be configured, got %q", got)
	}
	if got := form.SubmitTooltipStr.GetStatic(); got != "Saves the current schedule" {
		t.Errorf("expected submit tooltip to be configured, got %q", got)
	}
}

func TestSubmitButtonResolvableConfiguration(t *testing.T) {
	form := (&coreform.FormDefinitionResolvable[struct{}]{}).
		SubmitLabelFn(func(ctx *ctxform.FormSubmit[struct{}]) (string, error) { return "Dynamic", nil }).
		SubmitButtonFn(func(ctx *ctxform.FormSubmit[struct{}]) (templ.Component, error) {
			return templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
				_, err := io.WriteString(w, `<button type="submit">Go</button>`)
				return err
			}), nil
		})

	if form.SubmitLabelStr.Resolver == nil {
		t.Error("expected submit label resolver to be configured")
	}
	if form.SubmitButtonResolverFn == nil {
		t.Error("expected submit button resolver to be configured")
	}
}

func TestSubmitButtonCustomComponent(t *testing.T) {
	custom := templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		_, err := io.WriteString(w, `<button type="submit" class="custom-submit">Publish</button>`)
		return err
	})

	var output strings.Builder
	component := formview.NewForm(&coreform.FormConcrete{
		FEIDable:              id.StaticFEIDable("custom-submit-form"),
		SubmitVisibleBool:     true,
		SubmitButtonComponent: custom,
	})

	if err := component.Component().Render(context.Background(), &output); err != nil {
		t.Fatalf("render form: %v", err)
	}

	html := output.String()
	for _, expected := range []string{
		`class="custom-submit"`,
		"Publish",
		`type="submit"`,
	} {
		if !strings.Contains(html, expected) {
			t.Errorf("expected rendered form to contain %q", expected)
		}
	}
	if strings.Contains(html, "ir-btn-primary") {
		t.Error("default submit button must not render when a custom component is set")
	}
}

// A form says beside its submit that a save waits for uploads. One without a
// submit has no place for it.
func TestAFormHasAPlaceForANoticeBesideItsSubmit(t *testing.T) {
	for _, disabled := range []bool{false, true} {
		var output strings.Builder
		component := formview.NewForm(&coreform.FormConcrete{
			FEIDable:          id.StaticFEIDable("notice-form"),
			SubmitVisibleBool: true,
			DisabledBool:      disabled,
		})
		if err := component.Component().Render(context.Background(), &output); err != nil {
			t.Fatalf("render form: %v", err)
		}
		if got := strings.Contains(output.String(), `role="status"`); got == disabled {
			t.Errorf("disabled %v: a place for a notice %v", disabled, got)
		}
	}
}

func TestCardKeepsTheFormAsTheMorphRoot(t *testing.T) {
	var output strings.Builder
	component := formview.NewForm(&coreform.FormConcrete{
		FEIDable: id.StaticFEIDable("card-form"),
		CardBool: true,
	})

	if err := component.Component().Render(context.Background(), &output); err != nil {
		t.Fatalf("render card form: %v", err)
	}

	html := output.String()
	trimmedHTML := strings.TrimSpace(html)
	if !strings.HasPrefix(trimmedHTML, `<form `) {
		t.Fatalf("expected the form to remain the outerMorph root, got: %s", html)
	}
	if !strings.Contains(html, `class="ir-form `) || !strings.Contains(html, ` ir-form-card"`) {
		t.Fatalf("expected card form class, got %s", html)
	}
	if !strings.Contains(html, `data-form-card-surface`) {
		t.Fatalf("expected card form surface marker, got %s", html)
	}
	if strings.HasPrefix(html, `<div class="ir-card"`) {
		t.Fatalf("card form must keep the form as the response root, got %s", html)
	}
}
