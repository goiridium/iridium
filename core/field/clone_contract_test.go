package field_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/field/layout"
	"github.com/iridiumgo/iridium/core/field/layout/repeater"
	"github.com/iridiumgo/iridium/core/field/layout/tabs"
	"github.com/iridiumgo/iridium/core/field/layout/wizard"
	"github.com/iridiumgo/iridium/core/tools"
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
		})
	}
}

func TestBaseFieldCopiesPreserveDriverAndRelationshipConfiguration(t *testing.T) {
	baseField := field.NewBaseFormFieldResolvable[cloneContractModel]("Input")
	tools.SetFieldValue(
		&baseField.ModelDriver,
		func(*ctxDriver.Resolve) driver.IDriver[cloneContractModel] { return nil },
	)
	if baseField.Copy().ModelDriver.Resolver == nil {
		t.Fatal("ModelDriver resolver was not copied")
	}

	grid := layout.NewGridResolvable[cloneContractModel]("Grid").
		Schema(
			components.NewInputResolvable[cloneContractModel, string]("CompanyName").
				Relationship(field.Relationship{Name: "Company", Type: field.BelongsTo}),
		)
	copied := grid.Copy().(*layout.GridResolvable[cloneContractModel])
	if _, ok := copied.FieldRelationships["Company"]; !ok {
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
