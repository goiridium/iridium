package templates

var FormAliasImportTemplate = []string{
	"github.com/iridiumgo/iridium/core/field/components",
	"github.com/iridiumgo/iridium/core/field/layout",
	"github.com/iridiumgo/iridium/core/field/layout/tabs",
	"github.com/iridiumgo/iridium/core/context/ctxForm",
	"github.com/iridiumgo/iridium/core/form",
	"github.com/iridiumgo/iridium/core/driver",
	"github.com/iridiumgo/iridium/core/types",
	"github.com/iridiumgo/iridium/core/files",
	"github.com/iridiumgo/iridium/bootstrap/batch",
	"github.com/iridiumgo/iridium/core/field/layout/repeater",
	"github.com/iridiumgo/iridium/core/field/layout/wizard",
	"time",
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
// Each constructor returns a typed resolvable for one kind of input.
// 'name' must match the field path on the model — top-level fields just
// use the field name (e.g. "Name"), nested struct or slice access uses
// the gorilla-style path (e.g. "Address.Street", "Items[0].SKU").

// FormInput is the workhorse single-line text input.  Use .Email() /
// .Password() / .Number() / etc. to switch the underlying HTML type.
func FormInput(name string) *components.InputResolvable[{{.QualifiedTypeName}}, string] {
	return components.NewInputResolvable[{{.QualifiedTypeName}}, string](name)
}

// FormRadio renders a group of radio buttons backed by .Options(...).
// Use when the option set is small (~3-7) and you want all options
// visible at a glance.  For larger sets prefer FormSelect.
func FormRadio(name string) *components.RadioResolvable[{{.QualifiedTypeName}}, string] {
	return components.NewRadioResolvable[{{.QualifiedTypeName}}, string](name)
}

// FormSelect is a dropdown with optional search and remote loading.
// Use .Multiple() for multi-select, .Searchable() for type-ahead, and
// .SearchResultsUsing() for server-driven option lists.
func FormSelect(name string) *components.SelectResolvable[{{.QualifiedTypeName}}, string] {
	return components.NewSelectResolvable[{{.QualifiedTypeName}},string](name)
}

// FormTextArea is a multi-line text input.  Configure rows / autosize
// via the chained setters.
func FormTextArea(name string) *components.TextAreaResolvable[{{.QualifiedTypeName}},string] {
	return components.NewTextAreaResolvable[{{.QualifiedTypeName}},string](name)
}

// FormSwitch is a boolean toggle, rendered as a switch by default and
// optionally as a checkbox via .CheckBox() — same semantics either way.
func FormSwitch(name string) *components.SwitchResolvable[{{.QualifiedTypeName}},bool] {
	return components.NewSwitchResolvable[{{.QualifiedTypeName}},bool](name)
}

// FormTime is a date/time picker.  Use .HasTime() to include the time
// portion, .Range() for a from-to picker, .Multiple() for picking many.
func FormTime(name string) *components.TimeResolvable[{{.QualifiedTypeName}}, time.Time] {
	return components.NewTimeResolvable[{{.QualifiedTypeName}}, time.Time](name)
}

// FormRange is a numeric slider.  Configure .MinValue / .MaxValue /
// .Step() to define the slider's bounds and snap behaviour.
func FormRange(name string) *components.RangeResolvable[{{.QualifiedTypeName}}, float64] {
	return components.NewRangeResolvable[{{.QualifiedTypeName}},float64](name)
}

// FormFileUpload is a FilePond-backed uploader.  Pass one or more
// FilePondDriver instances to control where uploads land (filesystem,
// S3, custom).
func FormFileUpload(name string, drivers ...files.FilePondDriver) *components.FileUploadResolvable[{{.QualifiedTypeName}},string] {
	return components.NewFileUploadResolvable[{{.QualifiedTypeName}}](name, drivers...)
}

// FormCustom is the escape hatch — render any templ.Component as a
// form field while still participating in the form lifecycle (Fill,
// validation, submit).  Use for one-off widgets that don't fit the
// built-in field types.
func FormCustom(name string) *components.CustomResolvable[{{.QualifiedTypeName}}] {
	return components.NewCustomResolvable[{{.QualifiedTypeName}}](name)
}


// Form Layouts //
// Layouts don't carry data themselves — they shape how their children
// are rendered.  Mix them freely inside Schema(...).

// FormGrid arranges its children in a responsive column grid.  Configure
// per-breakpoint column counts via the chained setters.
func FormGrid(name string) *layout.GridResolvable[{{.QualifiedTypeName}}] {
	return layout.NewGridResolvable[{{.QualifiedTypeName}}](name)
}

// FormCard wraps its children in a visually-distinct card with an
// optional header.  Useful for grouping related fields.
func FormCard(name string) *layout.CardResolvable[{{.QualifiedTypeName}}] {
	return layout.NewCardResolvable[{{.QualifiedTypeName}}](name)
}

// FormFieldSet wraps its children in an HTML fieldset/legend pair —
// semantic grouping for accessibility, lighter visual treatment than
// FormCard.
func FormFieldSet(name string) *layout.FieldSetResolvable[{{.QualifiedTypeName}}] {
	return layout.NewFieldSetResolvable[{{.QualifiedTypeName}}](name)
}

// FormRepeater renders a repeating set of "card" sub-forms backed by
// a slice on the model.  Define the per-card schema once via .Schema()
// and the framework stamps it out N times based on the slice length.
// Supports add / delete / reorder server-side; see the repeater
// package for full configuration.
func FormRepeater(name string) *repeater.RepeaterResolvable[{{.QualifiedTypeName}}] {
	return repeater.NewRepeaterResolvable[{{.QualifiedTypeName}}](name)
}

// FormTabs is a tab strip.  Add tabs via .Schema(FormTab(...), ...).
// Useful for breaking up long forms into navigable sections — fields
// are still part of the same form lifecycle, only the chrome differs.
func FormTabs(name string) *tabs.TabContainerResolvable[{{.QualifiedTypeName}}] {
	return tabs.NewTabContainerResolvable[{{.QualifiedTypeName}}](name)
}

// FormTab is one tab inside a FormTabs container.  Its .Schema(...)
// holds the fields shown when this tab is active.
func FormTab(name string) *tabs.TabResolvable[{{.QualifiedTypeName}}] {
	return tabs.NewTabResolvable[{{.QualifiedTypeName}}](name)
}

// FormWizard is a multi-step "stepper" form layout.  Add steps via
// .Schema(WizardStep(...), ...).  All steps are part of the same form
// lifecycle — submitting on the final step posts every field across
// every step in one go.
//
// Use a wizard to chunk a long form into focused sections, especially
// when later steps depend on choices made earlier.  For a flat
// segmented form prefer FormTabs (no Back / Next, all sections always
// reachable).
func FormWizard(name string) *wizard.WizardResolvable[{{.QualifiedTypeName}}] {
	return wizard.NewWizardResolvable[{{.QualifiedTypeName}}](name)
}

// WizardStep is one step inside a FormWizard.  Configure its label,
// description, and icon for the header strip via the chained setters,
// and its fields via .Schema(...).
func WizardStep(name string) *wizard.WizardStepResolvable[{{.QualifiedTypeName}}] {
	return wizard.NewWizardStepResolvable[{{.QualifiedTypeName}}](name)
}

// Set writes a typed value into the form's data tree at the given
// path.  Use inside live hooks (AfterStateUpdated, etc.) to make one
// field's change drive another's value.  Path syntax follows Iridium's
// "::" delimiter — see ctxForm.Field for the full path grammar.
func Set[T types.Value](ctx *ctxForm.Field[{{.QualifiedTypeName}}], path string, values T) error {
	return ctx.SetArr(path, types.ToStringArr[T](values))
}

// Get reads a typed value from the form's data tree at the given path.
// Returns the zero value of T plus an error if the path is missing or
// the value can't be parsed into T.
func Get[T types.Value](ctx *ctxForm.Field[{{.QualifiedTypeName}}], path string) (T, error) {
	var zero T
	x, err := ctx.GetArr(path)
	if err != nil {
		return zero, err
	}
	parsed, err := types.Parse[T](x)
	if err != nil {
		return zero, err
	}
	return parsed, nil
}
func GetRaw[T types.Value](ctx *ctxForm.Field[{{.QualifiedTypeName}}], path string) (T, error) {
	var zero T
	x, err := ctx.GetRawArr(path)
	if err != nil {
		return zero, err
	}
	parsed, err := types.Parse[T](x)
	if err != nil {
		return zero, err
	}
	return parsed, nil
}
`

/*
func FormRepeater(name string) *repeater.RepeaterResolvable[{{.QualifiedTypeName}}] {
	return repeater.NewRepeaterResolvable[{{.QualifiedTypeName}}](name)
}
*/
