package layout

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/layout/wizard"
)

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
