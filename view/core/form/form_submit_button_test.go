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
	for _, expected := range []string{"Save changes", "Saves the current schedule", `type="submit"`, "ir-form-submit-tooltip"} {
		if !strings.Contains(html, expected) {
			t.Errorf("expected rendered form to contain %q", expected)
		}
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
