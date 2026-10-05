package layout_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/field/layout/wizard"
)

// A field placed directly in a wizard (not inside a step) never rendered: the
// view only renders steps. It now fails at boot, like a non-tab child of a tab
// container.
func TestWizardSchemaRejectsChildrenThatAreNotSteps(t *testing.T) {
	defer func() {
		recovered := recover()
		if recovered == nil {
			t.Fatal("expected a wizard with a field outside any step to panic")
		}
		if message := fmt.Sprint(recovered); !strings.Contains(message, `Wizard "Signup"`) || !strings.Contains(message, "WizardStep") {
			t.Fatalf("expected a message naming the wizard and WizardStep, got %q", message)
		}
	}()

	wizard.NewWizardResolvable[allLayoutModel]("Signup").Schema(
		wizard.NewWizardStepResolvable[allLayoutModel]("Account").
			Schema(components.NewInputResolvable[allLayoutModel, string]("WizardValue")),
		components.NewInputResolvable[allLayoutModel, string]("GridValue"),
	)
}
