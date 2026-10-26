package field_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/field/layout"
	"github.com/iridiumgo/iridium/core/field/layout/repeater"
	"github.com/iridiumgo/iridium/core/field/layout/tabs"
	"github.com/iridiumgo/iridium/core/field/layout/wizard"
)

type cloneContractModel struct{}

func TestEveryFormFieldCopyPreservesItsConcreteTypeAndEmbeddedState(t *testing.T) {
	fields := []field.IFormFieldResolvable[cloneContractModel]{
		components.NewInputResolvable[cloneContractModel, string]("Input"),
		components.NewRadioResolvable[cloneContractModel, string]("Radio"),
		components.NewSelectResolvable[cloneContractModel, string]("Select"),
		components.NewSwitchResolvable[cloneContractModel, bool]("Switch"),
		components.NewTextAreaResolvable[cloneContractModel, string]("TextArea"),
		components.NewColorResolvable[cloneContractModel, string]("Colour"),
		components.NewTimeResolvable[cloneContractModel, time.Time]("Time"),
		components.NewRangeResolvable[cloneContractModel, float64]("Range"),
		components.NewFileUploadResolvable[cloneContractModel]("FileUpload"),
		components.NewCustomResolvable[cloneContractModel]("Custom"),
		layout.NewGridResolvable[cloneContractModel]("Grid"),
		layout.NewCardResolvable[cloneContractModel]("Card"),
		layout.NewFieldSetResolvable[cloneContractModel]("FieldSet"),
		tabs.NewTabContainerResolvable[cloneContractModel]("Tabs"),
		tabs.NewTabResolvable[cloneContractModel]("Tab"),
		wizard.NewWizardResolvable[cloneContractModel]("Wizard"),
		wizard.NewWizardStepResolvable[cloneContractModel]("WizardStep"),
		repeater.NewRepeaterResolvable[cloneContractModel]("Repeater"),
		repeater.NewRepeaterCardResolvable[cloneContractModel]("[0]"),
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
	grid := layout.NewGridResolvable[cloneContractModel]("Grid").
		Schema(
			components.NewInputResolvable[cloneContractModel, string]("CompanyName").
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
