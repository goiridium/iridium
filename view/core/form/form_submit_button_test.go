package form_test

import (
	"context"
	"strings"
	"testing"

	coreform "github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/iridium/id"
	formview "github.com/iridiumgo/iridium/view/core/form"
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
		`hx-indicator="find .ir-form-submit-indicator"`,
		`hx-disinherit="hx-indicator"`,
		"ir-form-submit-indicator",
	} {
		if !strings.Contains(html, expected) {
			t.Errorf("expected rendered form to contain %q", expected)
		}
	}
	if strings.Contains(html, `id="htmx-indicator"`) {
		t.Error("submit indicator must not use a page-global id")
	}
	if strings.Contains(html, `class="htmx-indicator ir-form-submit-indicator"`) {
		t.Error("submit indicator must not inherit generic ancestor request state")
	}
}

func TestSubmitButtonConfiguration(t *testing.T) {
	form := (&coreform.FormResolvable[struct{}]{}).
		WithSubmitLabel("Save changes").
		WithSubmitTooltip("Saves the current schedule")

	if form.SubmitLabelStr != "Save changes" {
		t.Errorf("expected submit label to be configured, got %q", form.SubmitLabelStr)
	}
	if form.SubmitTooltipStr != "Saves the current schedule" {
		t.Errorf("expected submit tooltip to be configured, got %q", form.SubmitTooltipStr)
	}
}

func TestCardWrapsFormOutsideHTMXTarget(t *testing.T) {
	var output strings.Builder
	component := formview.NewForm(&coreform.FormConcrete{
		FEIDable: id.StaticFEIDable("card-form"),
		CardBool: true,
	})

	if err := component.Component().Render(context.Background(), &output); err != nil {
		t.Fatalf("render card form: %v", err)
	}

	html := output.String()
	wrapper := `<div class="ir-card" data-form-card-wrapper>`
	if !strings.Contains(html, wrapper) {
		t.Fatalf("expected card form wrapper %q, got %s", wrapper, html)
	}
	if strings.Index(html, wrapper) > strings.Index(html, "<form") {
		t.Fatal("card wrapper must remain outside the form morph target")
	}
}
