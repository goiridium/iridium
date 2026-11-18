package field_test

import (
	"reflect"
	"testing"

	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/field/layout"
	"github.com/goiridium/iridium/core/field/layout/repeater"
	"github.com/goiridium/iridium/core/field/layout/tabs"
	"github.com/goiridium/iridium/core/field/layout/wizard"
)

type cloneContractModel struct{}

func TestEveryFormFieldCopyPreservesItsConcreteTypeAndEmbeddedState(t *testing.T) {
	fields := []field.IFormFieldResolvable[cloneContractModel]{
		fields.NewInput[cloneContractModel]("Input"),
		fields.NewRadio[cloneContractModel]("Radio"),
		fields.NewSelect[cloneContractModel]("Select"),
		fields.NewSwitch[cloneContractModel]("Switch"),
		fields.NewTextArea[cloneContractModel]("TextArea"),
		fields.NewColor[cloneContractModel]("Colour"),
		fields.NewTime[cloneContractModel]("Time"),
		fields.NewRange[cloneContractModel]("Range"),
		fields.NewFileUpload[cloneContractModel]("FileUpload"),
		fields.NewCustom[cloneContractModel]("Custom"),
		layout.NewGrid[cloneContractModel]("Grid"),
		layout.NewCard[cloneContractModel]("Card"),
		layout.NewFieldSet[cloneContractModel]("FieldSet"),
		tabs.NewTabContainer[cloneContractModel]("Tabs"),
		tabs.NewTab[cloneContractModel]("Tab"),
		wizard.NewWizard[cloneContractModel]("Wizard"),
		wizard.NewWizardStep[cloneContractModel]("WizardStep"),
		repeater.NewRepeater[cloneContractModel]("Repeater"),
		repeater.NewRepeaterCard[cloneContractModel]("[0]"),
	}

	for _, original := range fields {
		original := original
		t.Run(reflect.TypeOf(original).String(), func(t *testing.T) {
			copied := original.Copy()
			if reflect.TypeOf(copied) != reflect.TypeOf(original) {
				t.Fatalf("Copy() returned %T, want %T", copied, original)
			}
			assertEmbeddedPointersAreSet(t, reflect.ValueOf(copied))
			// The form lifecycle reaches a field's hooks and options through
			// its node, so a copy's node must lead to the copy.
			base := field.FormBase(copied)
			if base == nil || base == field.FormBase(original) {
				t.Fatal("the copy's node does not lead to the copy's own base")
			}
			if base.FieldNode() != copied.FieldNode() || copied.FieldNode().Actionable() != base.Actionable {
				t.Fatal("the copy's node and base disagree")
			}
		})
	}
}

func TestLayoutCopiesKeepTheirFieldsRelationships(t *testing.T) {
	grid := layout.NewGrid[cloneContractModel]("Grid").
		Schema(
			fields.NewInput[cloneContractModel]("CompanyName").
				Relationship(field.Relationship{Name: "Company", Type: field.BelongsTo}),
		)
	copied := grid.Copy().(*layout.GridResolvable[cloneContractModel])
	if _, ok := copied.FieldNode().Relationships()["Company"]; !ok {
		t.Fatal("layout relationship metadata was not copied")
	}
}

func assertEmbeddedPointersAreSet(t *testing.T, value reflect.Value) {
	t.Helper()
	if value.Kind() == reflect.Pointer {
		if value.IsNil() {
			t.Fatalf("%s contains a nil embedded pointer", value.Type())
		}
		value = value.Elem()
	}
	if value.Kind() != reflect.Struct {
		return
	}
	for i := 0; i < value.NumField(); i++ {
		structField := value.Type().Field(i)
		if !structField.Anonymous || value.Field(i).Kind() != reflect.Pointer {
			continue
		}
		assertEmbeddedPointersAreSet(t, value.Field(i))
	}
}
