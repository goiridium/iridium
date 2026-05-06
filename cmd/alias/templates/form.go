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

func FormInput(name string) *components.InputResolvable[{{.QualifiedTypeName}}, string] {
	return components.NewInputResolvable[{{.QualifiedTypeName}}, string](name)
}

func FormRadio(name string) *components.RadioResolvable[{{.QualifiedTypeName}}, string] {
	return components.NewRadioResolvable[{{.QualifiedTypeName}}, string](name)
}

func FormSelect(name string) *components.SelectResolvable[{{.QualifiedTypeName}}, string] {
	return components.NewSelectResolvable[{{.QualifiedTypeName}},string](name)
}

func FormTextArea(name string) *components.TextAreaResolvable[{{.QualifiedTypeName}},string] {
	return components.NewTextAreaResolvable[{{.QualifiedTypeName}},string](name)
}

func FormSwitch(name string) *components.SwitchResolvable[{{.QualifiedTypeName}},bool] {
	return components.NewSwitchResolvable[{{.QualifiedTypeName}},bool](name)
}

func FormTime(name string) *components.TimeResolvable[{{.QualifiedTypeName}}, time.Time] {
	return components.NewTimeResolvable[{{.QualifiedTypeName}}, time.Time](name)
}

func FormRange(name string) *components.RangeResolvable[{{.QualifiedTypeName}}, float64] {
	return components.NewRangeResolvable[{{.QualifiedTypeName}},float64](name)
}

func FormFileUpload(name string, drivers ...files.FilePondDriver) *components.FileUploadResolvable[{{.QualifiedTypeName}},string] {
	return components.NewFileUploadResolvable[{{.QualifiedTypeName}}](name, drivers...)
}

func FormCustom(name string) *components.CustomResolvable[{{.QualifiedTypeName}}] {
	return components.NewCustomResolvable[{{.QualifiedTypeName}}](name)
}


// Form Layouts //

func FormGrid(name string) *layout.GridResolvable[{{.QualifiedTypeName}}] {
	return layout.NewGridResolvable[{{.QualifiedTypeName}}](name)
}

func FormCard(name string) *layout.CardResolvable[{{.QualifiedTypeName}}] {
	return layout.NewCardResolvable[{{.QualifiedTypeName}}](name)
}

func FormFieldSet(name string) *layout.FieldSetResolvable[{{.QualifiedTypeName}}] {
	return layout.NewFieldSetResolvable[{{.QualifiedTypeName}}](name)
}

func FormRepeater(name string) *repeater.RepeaterResolvable[{{.QualifiedTypeName}}] {
	return repeater.NewRepeaterResolvable[{{.QualifiedTypeName}}](name)
}

func FormTabs(name string) *tabs.TabContainerResolvable[{{.QualifiedTypeName}}] {
	return tabs.NewTabContainerResolvable[{{.QualifiedTypeName}}](name)
}

func FormTab(name string) *tabs.TabResolvable[{{.QualifiedTypeName}}] {
	return tabs.NewTabResolvable[{{.QualifiedTypeName}}](name)
}

func Set[T types.Value](ctx *ctxForm.Field[{{.QualifiedTypeName}}], path string, values T) error {
	return ctx.SetArr(path, types.ToStringArr[T](values))
}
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
