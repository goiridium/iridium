package templates

var FormAliasImportTemplate = []string{
	"github.com/goiridium/iridium/core/field/components",
	"github.com/goiridium/iridium/core/field/display",
	"github.com/goiridium/iridium/core/field/layout",
	"github.com/goiridium/iridium/core/field/layout/tabs",
	"github.com/goiridium/iridium/core/context/ctxForm",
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
type FieldContext = *ctxForm.Field[{{.QualifiedTypeName}}]

func Form(d ...driver.IDriver[{{.QualifiedTypeName}}]) *form.FormDefinitionResolvable[{{.QualifiedTypeName}}] {
	if len(d) == 0 {
		return form.NewForm[{{.QualifiedTypeName}}](nil)
	} else if len(d) == 1 {
		return form.NewForm[{{.QualifiedTypeName}}](d[0])
	} else {
		panic("Form function accepts at most one driver argument")
	}
}

// Form Fields //

// FormInput is a single line text-input.
func FormInput(name string) *components.InputResolvable[{{.QualifiedTypeName}}] {
	return components.NewInputResolvable[{{.QualifiedTypeName}}](name)
}

// FormRadio renders a group of radio buttons backed by .Options(...).
func FormRadio(name string) *components.RadioResolvable[{{.QualifiedTypeName}}] {
	return components.NewRadioResolvable[{{.QualifiedTypeName}}](name)
}

// FormSelect is a dropdown with optional search and remote loading.
func FormSelect(name string) *components.SelectResolvable[{{.QualifiedTypeName}}] {
	return components.NewSelectResolvable[{{.QualifiedTypeName}}](name)
}

// FormTextArea is a multi-line text input. 
func FormTextArea(name string) *components.TextAreaResolvable[{{.QualifiedTypeName}}] {
	return components.NewTextAreaResolvable[{{.QualifiedTypeName}}](name)
}

// FormSwitch is a boolean toggle. Can be turned into a Checkbox as well through its configuration.
func FormSwitch(name string) *components.SwitchResolvable[{{.QualifiedTypeName}}] {
	return components.NewSwitchResolvable[{{.QualifiedTypeName}}](name)
}

// FormColorPicker displays a native colour selector on the form. 
func FormColorPicker(name string) *components.ColorResolvable[{{.QualifiedTypeName}}] {
	return components.NewColorResolvable[{{.QualifiedTypeName}}](name)
}

// FormTime is a date/time picker.
func FormTime(name string) *components.TimeResolvable[{{.QualifiedTypeName}}] {
	return components.NewTimeResolvable[{{.QualifiedTypeName}}](name)
}

// FormRange is a numeric slider.
func FormRange(name string) *components.RangeResolvable[{{.QualifiedTypeName}}] {
	return components.NewRangeResolvable[{{.QualifiedTypeName}}](name)
}

// FormFileUpload is a FilePond-backed uploader. Pass one or more
// FilePondDriver instances to control where uploads land (filesystem,
// S3, custom).
func FormFileUpload(name string, drivers ...files.FilePondDriver) *components.FileUploadResolvable[{{.QualifiedTypeName}}] {
	return components.NewFileUploadResolvable[{{.QualifiedTypeName}}](name, drivers...)
}

// FormCustom allows for a custom templ component to be rendered apart of a form.
func FormCustom(name string) *components.CustomResolvable[{{.QualifiedTypeName}}] {
	return components.NewCustomResolvable[{{.QualifiedTypeName}}](name)
}

// Display fields: a record's values shown in place of inputs. They sit in
// a form's schema like fields; a view page is a form of display fields.

// DisplayText shows a value as text: numbers, money, dates, links, lists.
func DisplayText(name string) *display.TextResolvable[{{.QualifiedTypeName}}] {
	return display.NewTextResolvable[{{.QualifiedTypeName}}](name)
}

// DisplayBadge shows each value as a badge whose style can follow the value.
func DisplayBadge(name string) *display.BadgeResolvable[{{.QualifiedTypeName}}] {
	return display.NewBadgeResolvable[{{.QualifiedTypeName}}](name)
}

// DisplayIcon shows each value as an icon; a bool shows as a check or a cross.
func DisplayIcon(name string) *display.IconResolvable[{{.QualifiedTypeName}}] {
	return display.NewIconResolvable[{{.QualifiedTypeName}}](name)
}

// DisplayImage shows each value as an image.
func DisplayImage(name string) *display.ImageResolvable[{{.QualifiedTypeName}}] {
	return display.NewImageResolvable[{{.QualifiedTypeName}}](name)
}

// DisplayColor shows each value as a colour swatch beside its text.
func DisplayColor(name string) *display.ColorResolvable[{{.QualifiedTypeName}}] {
	return display.NewColorResolvable[{{.QualifiedTypeName}}](name)
}

// DisplayKeyValue shows a []Pair field as a table of keys and values.
func DisplayKeyValue(name string) *display.KeyValueResolvable[{{.QualifiedTypeName}}] {
	return display.NewKeyValueResolvable[{{.QualifiedTypeName}}](name)
}

// DisplayRepeater shows each item of a slice field with the display fields
// in its .Schema().
func DisplayRepeater(name string) *display.RepeaterResolvable[{{.QualifiedTypeName}}] {
	return display.NewRepeaterResolvable[{{.QualifiedTypeName}}](name)
}

// Form Layouts //

// FormGrid is an invisible <div> element that group form elements together.
func FormGrid(name string) *layout.GridResolvable[{{.QualifiedTypeName}}] {
	return layout.NewGridResolvable[{{.QualifiedTypeName}}](name)
}

// FormCard wraps its children in a card with an
// optional header.
func FormCard(name string) *layout.CardResolvable[{{.QualifiedTypeName}}] {
	return layout.NewCardResolvable[{{.QualifiedTypeName}}](name)
}

// FormFieldSet wraps its children in an HTML fieldset/legend pair.
func FormFieldSet(name string) *layout.FieldSetResolvable[{{.QualifiedTypeName}}] {
	return layout.NewFieldSetResolvable[{{.QualifiedTypeName}}](name)
}

// FormRepeater renders repeating card sub-forms backed by a slice or fixed
// array on the model. Define the per-card schema once via .Schema(); fixed
// arrays should also use .FixedCount() to lock the UI to the model's length.
// Supports add / delete / reorder server-side; see the repeater
// package for full configuration.
func FormRepeater(name string) *repeater.RepeaterResolvable[{{.QualifiedTypeName}}] {
	return repeater.NewRepeaterResolvable[{{.QualifiedTypeName}}](name)
}

// FormKeyValue edits an ordered list of string pairs as rows of key and value
// inputs, saved into a []Pair on the model (GORM's json serializer stores it
// in one column). Rows can be added and deleted; .Reorderable() lets the user
// drag them. Every row needs a key, and keys must be distinct.
func FormKeyValue(name string) *repeater.KeyValueResolvable[{{.QualifiedTypeName}}] {
	return repeater.NewKeyValueResolvable[{{.QualifiedTypeName}}](name)
}

// FormTabs is a tab strip. Pass a list of FormTab to its .Schema() method
// to allow users to swap between different subviews of your form.
func FormTabs(name string) *tabs.TabContainerResolvable[{{.QualifiedTypeName}}] {
	return tabs.NewTabContainerResolvable[{{.QualifiedTypeName}}](name)
}

// FormTab is one tab inside a FormTabs container.
func FormTab(name string) *tabs.TabResolvable[{{.QualifiedTypeName}}] {
	return tabs.NewTabResolvable[{{.QualifiedTypeName}}](name)
}

// FormWizard is a multi-step "stepper" form layout. Pass a list of
// WizardStep to its .Schema() method; the form's Submit shows on the last step.
func FormWizard(name string) *wizard.WizardResolvable[{{.QualifiedTypeName}}] {
	return wizard.NewWizardResolvable[{{.QualifiedTypeName}}](name)
}

// WizardStep is one step inside a FormWizard. Its fields sit in a grid, as a
// FormTab's do.
func WizardStep(name string) *wizard.WizardStepResolvable[{{.QualifiedTypeName}}] {
	return wizard.NewWizardStepResolvable[{{.QualifiedTypeName}}](name)
}
`
