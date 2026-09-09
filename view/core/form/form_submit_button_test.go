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
		`hx-indicator:inherited="find .ir-form-submit-indicator"`,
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
	if strings.Contains(html, `hx-disinherit=`) {
		t.Error("htmx 4 must not render the removed hx-disinherit attribute")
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
