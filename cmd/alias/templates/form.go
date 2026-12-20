package templates

var FormAliasImportTemplate = []string{
	"github.com/goiridium/iridium/core/ref",
	"github.com/goiridium/iridium/core/field/fields",
	"github.com/goiridium/iridium/core/field/display",
	"github.com/goiridium/iridium/core/field/layout",
	"github.com/goiridium/iridium/core/field/layout/tabs",
	"github.com/goiridium/iridium/core/context/ctxform",
	"github.com/goiridium/iridium/core/form",
	"github.com/goiridium/iridium/core/driver",
	"github.com/goiridium/iridium/core/files",
	"github.com/goiridium/iridium/core/field/layout/repeater",
	"github.com/goiridium/iridium/core/field/layout/wizard",
}

var FormAliasTemplate = `
/*########*/
/*# Form #*/
/*########*/

type {{.TypeName}}Form = form.FormDefinitionResolvable[{{.QualifiedTypeName}}]
type FieldContext = *ctxform.Field[{{.QualifiedTypeName}}]

func Form(d ...driver.IDriver[{{.QualifiedTypeName}}]) *form.FormDefinitionResolvable[{{.QualifiedTypeName}}] {
	if len(d) == 0 {
		return form.New[{{.QualifiedTypeName}}](nil)
	} else if len(d) == 1 {
		return form.New[{{.QualifiedTypeName}}](d[0])
	} else {
		panic("Form function accepts at most one driver argument")
	}
}

// Form Fields //

// FormInput is a single line text-input.
func FormInput[K {{.Key}}](name K) *fields.InputResolvable[{{.QualifiedTypeName}}] {
	return fields.NewInput[{{.QualifiedTypeName}}](name)
}

// FormRadio renders a group of radio buttons backed by .Options(...).
func FormRadio[K {{.Key}}](name K) *fields.RadioResolvable[{{.QualifiedTypeName}}] {
	return fields.NewRadio[{{.QualifiedTypeName}}](name)
}

// FormSelect is a dropdown with optional search and remote loading.
func FormSelect[K {{.Key}}](name K) *fields.SelectResolvable[{{.QualifiedTypeName}}] {
	return fields.NewSelect[{{.QualifiedTypeName}}](name)
}

// FormTextArea is a multi-line text input. 
func FormTextArea[K {{.Key}}](name K) *fields.TextAreaResolvable[{{.QualifiedTypeName}}] {
	return fields.NewTextArea[{{.QualifiedTypeName}}](name)
}

// FormSwitch is a boolean toggle. Can be turned into a Checkbox as well through its configuration.
func FormSwitch[K {{.BoolKey}}](name K) *fields.SwitchResolvable[{{.QualifiedTypeName}}] {
	return fields.NewSwitch[{{.QualifiedTypeName}}](name)
}

// FormColorPicker displays a native colour selector on the form. 
func FormColorPicker[K {{.Key}}](name K) *fields.ColorResolvable[{{.QualifiedTypeName}}] {
	return fields.NewColor[{{.QualifiedTypeName}}](name)
}

// FormTime is a date/time picker.
func FormTime[K {{.Key}}](name K) *fields.TimeResolvable[{{.QualifiedTypeName}}] {
	return fields.NewTime[{{.QualifiedTypeName}}](name)
}

// FormRange is a numeric slider.
func FormRange[K {{.Key}}](name K) *fields.RangeResolvable[{{.QualifiedTypeName}}] {
	return fields.NewRange[{{.QualifiedTypeName}}](name)
}

// FormFileUpload is a FilePond-backed uploader. Pass one or more
// FilePondDriver instances to control where uploads land (filesystem,
// S3, custom).
func FormFileUpload[K {{.Key}}](name K, drivers ...files.FilePondDriver) *fields.FileUploadResolvable[{{.QualifiedTypeName}}] {
	return fields.NewFileUpload[{{.QualifiedTypeName}}](name, drivers...)
}

// FormCustom allows for a custom templ component to be rendered apart of a form.
func FormCustom[K {{.Key}}](name K) *fields.CustomResolvable[{{.QualifiedTypeName}}] {
	return fields.NewCustom[{{.QualifiedTypeName}}](name)
}

// Display fields: a record's values shown in place of inputs. They sit in
// a form's schema like fields; a view page is a form of display fields.

// DisplayText shows a value as text: numbers, money, dates, links, lists.
func DisplayText[K {{.Key}}](name K) *display.TextResolvable[{{.QualifiedTypeName}}] {
	return display.NewText[{{.QualifiedTypeName}}](name)
}

// DisplayBadge shows each value as a badge whose style can follow the value.
func DisplayBadge[K {{.Key}}](name K) *display.BadgeResolvable[{{.QualifiedTypeName}}] {
	return display.NewBadge[{{.QualifiedTypeName}}](name)
}

// DisplayIcon shows each value as an icon; a bool shows as a check or a cross.
func DisplayIcon[K {{.Key}}](name K) *display.IconResolvable[{{.QualifiedTypeName}}] {
	return display.NewIcon[{{.QualifiedTypeName}}](name)
}

// DisplayImage shows each value as an image.
func DisplayImage[K {{.Key}}](name K) *display.ImageResolvable[{{.QualifiedTypeName}}] {
	return display.NewImage[{{.QualifiedTypeName}}](name)
}

// DisplayColor shows each value as a colour swatch beside its text.
func DisplayColor[K {{.Key}}](name K) *display.ColorResolvable[{{.QualifiedTypeName}}] {
	return display.NewColor[{{.QualifiedTypeName}}](name)
}

// DisplayKeyValue shows a []Pair field as a table of keys and values.
func DisplayKeyValue[K {{.Key}}](name K) *display.KeyValueResolvable[{{.QualifiedTypeName}}] {
	return display.NewKeyValue[{{.QualifiedTypeName}}](name)
}

// DisplayRepeater shows each item of a slice field with the display fields
// in its .Schema().
func DisplayRepeater[K {{.Key}}](name K) *display.RepeaterResolvable[{{.QualifiedTypeName}}] {
	return display.NewRepeater[{{.QualifiedTypeName}}](name)
}

// Form Layouts //

// FormGrid is an invisible <div> element that group form elements together.
func FormGrid(name string) *layout.GridResolvable[{{.QualifiedTypeName}}] {
	return layout.NewGrid[{{.QualifiedTypeName}}](name)
}

// FormCard wraps its children in a card with an
// optional header.
func FormCard(name string) *layout.CardResolvable[{{.QualifiedTypeName}}] {
	return layout.NewCard[{{.QualifiedTypeName}}](name)
}

// FormFieldSet wraps its children in an HTML fieldset/legend pair.
func FormFieldSet(name string) *layout.FieldSetResolvable[{{.QualifiedTypeName}}] {
	return layout.NewFieldSet[{{.QualifiedTypeName}}](name)
}

// FormRepeater renders repeating card sub-forms backed by a slice or fixed
// array on the model. Define the per-card schema once via .Schema(); fixed
// arrays should also use .FixedCount() to lock the UI to the model's length.
// Supports add / delete / reorder server-side; see the repeater
// package for full configuration.
func FormRepeater[K {{.Key}}](name K) *repeater.RepeaterResolvable[{{.QualifiedTypeName}}] {
	return repeater.NewRepeater[{{.QualifiedTypeName}}](name)
}

// FormKeyValue edits an ordered list of string pairs as rows of key and value
// inputs, saved into a []Pair on the model (GORM's json serializer stores it
// in one column). Rows can be added and deleted; .Reorderable() lets the user
// drag them. Every row needs a key, and keys must be distinct.
func FormKeyValue[K {{.Key}}](name K) *repeater.KeyValueResolvable[{{.QualifiedTypeName}}] {
	return repeater.NewKeyValue[{{.QualifiedTypeName}}](name)
}

// FormTabs is a tab strip. Pass a list of FormTab to its .Schema() method
// to allow users to swap between different subviews of your form.
func FormTabs(name string) *tabs.TabContainerResolvable[{{.QualifiedTypeName}}] {
	return tabs.NewTabContainer[{{.QualifiedTypeName}}](name)
}

// FormTab is one tab inside a FormTabs container.
func FormTab(name string) *tabs.TabResolvable[{{.QualifiedTypeName}}] {
	return tabs.NewTab[{{.QualifiedTypeName}}](name)
}

// FormWizard is a multi-step "stepper" form layout. Pass a list of
// WizardStep to its .Schema() method; the form's Submit shows on the last step.
func FormWizard(name string) *wizard.WizardResolvable[{{.QualifiedTypeName}}] {
	return wizard.NewWizard[{{.QualifiedTypeName}}](name)
}

// WizardStep is one step inside a FormWizard. Its fields sit in a grid, as a
// FormTab's do.
func WizardStep(name string) *wizard.WizardStepResolvable[{{.QualifiedTypeName}}] {
	return wizard.NewWizardStep[{{.QualifiedTypeName}}](name)
}
`
