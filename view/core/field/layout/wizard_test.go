package layout

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/field/layout/repeater"
	"github.com/iridiumgo/iridium/core/field/layout/wizard"
)

// A hidden step rendered nothing inside, but it stayed in the step list: its
// label and marker showed, it counted towards the steps, and the user could
// move to it and find it empty.
func TestWizardLeavesHiddenStepsOut(t *testing.T) {
	step := func(name string, hidden bool) field.IField {
		s := &wizard.WizardStepConcrete{BaseFormFieldLayoutConcrete: field.NewBaseFormFieldLayoutConcrete(name), LabelStr: name}
		s.HiddenBool = hidden
		return s
	}
	w := &wizard.WizardConcrete{BaseFormFieldLayoutConcrete: field.NewBaseFormFieldLayoutConcrete("Setup")}
	w.Fields = []field.IField{step("Account", false), step("Billing", true), step("Profile", false)}

	var rendered bytes.Buffer
	if err := NewWizard(w).Component().Render(context.Background(), &rendered); err != nil {
		t.Fatalf("render wizard: %v", err)
	}
	out := rendered.String()
	if strings.Contains(out, "Billing") || !strings.Contains(out, "stepCount: 2") || strings.Contains(out, `data-step-index="2"`) {
		t.Fatalf("the hidden step is still in the wizard: %s", out)
	}
}

// A live update that shows or hides a step changes the step count in x-data,
// but the morph keeps the component's state, so the wizard kept its old count
// and could point past the last step. The count and each step's key are
// rendered where the component can read them after a morph.
func TestWizardRendersItsStepCountAndKeys(t *testing.T) {
	step := func(name string, hidden bool) field.IField {
		s := &wizard.WizardStepConcrete{BaseFormFieldLayoutConcrete: field.NewBaseFormFieldLayoutConcrete(name), LabelStr: name}
		s.HiddenBool = hidden
		return s
	}
	w := &wizard.WizardConcrete{BaseFormFieldLayoutConcrete: field.NewBaseFormFieldLayoutConcrete("Setup")}
	w.Fields = []field.IField{step("Account", false), step("Billing", true), step("Profile", false)}

	var rendered bytes.Buffer
	if err := NewWizard(w).Component().Render(context.Background(), &rendered); err != nil {
		t.Fatalf("render wizard: %v", err)
	}
	out := rendered.String()
	for _, expected := range []string{`data-step-count="2"`, `data-step-key="Account"`, `data-step-key="Profile"`} {
		if !strings.Contains(out, expected) {
			t.Errorf("expected %s in %s", expected, out)
		}
	}
}

// A wizard step rendered its children without checking Hidden, and a custom
// field (like a repeater) did not check it either, so a hidden custom field
// inside a step was rendered with its content.
func TestWizardStepSkipsHiddenFields(t *testing.T) {
	custom := components.NewCustomConcrete("Secret")
	custom.TemplComponent = templ.Raw("secret-content")
	custom.HiddenBool = true
	hiddenRepeater := &repeater.RepeaterConcrete{BaseFormFieldLayoutConcrete: field.NewBaseFormFieldLayoutConcrete("Rows")}
	hiddenRepeater.HiddenBool = true
	visible := components.NewCustomConcrete("Shown")
	visible.TemplComponent = templ.Raw("shown-content")
	step := &wizard.WizardStepConcrete{BaseFormFieldLayoutConcrete: field.NewBaseFormFieldLayoutConcrete("Account")}
	step.Fields = []field.IField{custom, hiddenRepeater, visible}

	var rendered bytes.Buffer
	if err := NewWizardStep(step).Component().Render(context.Background(), &rendered); err != nil {
		t.Fatalf("render wizard step: %v", err)
	}
	if out := rendered.String(); strings.Contains(out, "secret-content") || !strings.Contains(out, "shown-content") {
		t.Fatalf("a wizard step rendered %q; want only the visible field", out)
	}
	for _, hidden := range []field.IField{custom, hiddenRepeater} {
		var own bytes.Buffer
		if err := hidden.Component().Render(context.Background(), &own); err != nil || own.Len() != 0 {
			t.Fatalf("hidden %s rendered %q (err %v)", hidden.GetName(), own.String(), err)
		}
	}
}

// Each step must listen for validation errors surfacing inside it so the
// wizard can open that step (wizard.js revealStep); without it an error on an
// earlier step stayed hidden behind the last one, where Submit lives.
func TestWizardStepsRevealValidationErrors(t *testing.T) {
	step := func(name string) field.IField {
		return &wizard.WizardStepConcrete{BaseFormFieldLayoutConcrete: field.NewBaseFormFieldLayoutConcrete(name)}
	}
	w := &wizard.WizardConcrete{BaseFormFieldLayoutConcrete: field.NewBaseFormFieldLayoutConcrete("Setup")}
	w.Fields = []field.IField{step("Account"), step("Profile")}

	var rendered bytes.Buffer
	if err := NewWizard(w).Component().Render(context.Background(), &rendered); err != nil {
		t.Fatalf("render wizard: %v", err)
	}
	out := rendered.String()
	for _, index := range []string{"0", "1"} {
		want := `data-step-index="` + index + `" @iridium:validation-error-visible="revealStep"`
		if !strings.Contains(out, want) {
			t.Fatalf("step %s does not reveal validation errors; want %q in %s", index, want, out)
		}
	}
}
