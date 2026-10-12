package layout

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/field"
	corelayout "github.com/iridiumgo/iridium/core/field/layout"
	"github.com/iridiumgo/iridium/core/field/layout/wizard"
)

// Attributes and AttributesFn resolved onto the grid, card, fieldset and
// wizard step layouts, but their views never rendered them, so the
// attributes were silently dropped.
func TestLayoutsRenderTheirAttributes(t *testing.T) {
	attributes := templ.Attributes{"data-layout-probe": "1"}

	grid := corelayout.NewGridConcrete("Grid")
	grid.AttributesMap = attributes
	card := corelayout.NewCardConcrete("Card")
	card.AttributesMap = attributes
	fieldset := corelayout.NewFieldSetConcrete("Fieldset")
	fieldset.AttributesMap = attributes
	step := &wizard.WizardStepConcrete{BaseFormFieldLayoutConcrete: field.NewBaseFormFieldLayoutConcrete("Step"), LabelStr: "Step"}
	step.AttributesMap = attributes
	steps := &wizard.WizardConcrete{BaseFormFieldLayoutConcrete: field.NewBaseFormFieldLayoutConcrete("Steps")}
	steps.Fields = []field.IField{step}

	for name, component := range map[string]templ.Component{
		"grid":        NewGrid(grid).Component(),
		"card":        NewCard(card).Component(),
		"fieldset":    NewFieldset(fieldset).Component(),
		"wizard step": NewWizard(steps).Component(),
	} {
		var rendered bytes.Buffer
		if err := component.Render(context.Background(), &rendered); err != nil {
			t.Fatalf("render %s: %v", name, err)
		}
		if !strings.Contains(rendered.String(), `data-layout-probe="1"`) {
			t.Errorf("the %s dropped its attributes: %s", name, rendered.String())
		}
	}
}
