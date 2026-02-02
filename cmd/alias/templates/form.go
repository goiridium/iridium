package templates

var FormAliasImportTemplate = []string{
	"github.com/iridiumgo/iridium/core/field/components",
	"github.com/iridiumgo/iridium/core/field/layout",
	"github.com/iridiumgo/iridium/core/field/layout/repeater",
	"github.com/iridiumgo/iridium/core/field/layout/tabs",
	"github.com/iridiumgo/iridium/core/context/ctxPage",
	"github.com/iridiumgo/iridium/core/form",
	"github.com/iridiumgo/iridium/core/driver",
	"github.com/iridiumgo/iridium/core/types",
	"time",
}

var FormAliasTemplate = `
/*########*/
/*# Form #*/
/*########*/

type {{.TypeName}}Form = form.FormDefinitionResolvable[{{.QualifiedTypeName}}]
type FieldContext = *ctxPage.Field[{{.QualifiedTypeName}}]

func Form(driver ...driver.IDriver[{{.QualifiedTypeName}}]) *form.FormDefinitionResolvable[{{.QualifiedTypeName}}] {
	if len(driver) == 0 {
		return form.NewForm[{{.QualifiedTypeName}}](nil)
	} else if len(driver) == 1 {
		return form.NewForm[{{.QualifiedTypeName}}](driver[0])
	} else {
		panic("Form function accepts at most one driver argument")
	}
}

// Form Fields

func FormInput(name string) *components.InputResolvable[{{.QualifiedTypeName}}] {
	return components.NewInputResolvable[{{.QualifiedTypeName}}](name)
}

func FormRadio(name string) *components.RadioResolvable[{{.QualifiedTypeName}}] {
	return components.NewRadioResolvable[{{.QualifiedTypeName}}](name)
}

func FormSelect(name string) *components.SelectResolvable[{{.QualifiedTypeName}}] {
	return components.NewSelectResolvable[{{.QualifiedTypeName}}](name)
}

func FormTextArea(name string) *components.TextAreaResolvable[{{.QualifiedTypeName}}] {
	return components.NewTextAreaResolvable[{{.QualifiedTypeName}}](name)
}

func FormSwitch(name string) *components.SwitchResolvable[{{.QualifiedTypeName}}] {
	return components.NewSwitchResolvable[{{.QualifiedTypeName}}](name)
}

func FormTime(name string) *components.TimeResolvable[{{.QualifiedTypeName}}, time.Time] {
	return components.NewTimeResolvable[{{.QualifiedTypeName}}](name)
}

func FormRange(name string) *components.RangeResolvable[{{.QualifiedTypeName}}] {
	return components.NewRangeResolvable[{{.QualifiedTypeName}}](name)
}

func FormFileUpload(name string) *components.FileUploadResolvable[{{.QualifiedTypeName}}] {
	return components.NewFileUploadResolvable[{{.QualifiedTypeName}}](name)
}

func FormCustom(name string) *components.CustomResolvable[{{.QualifiedTypeName}}] {
	return components.NewCustomResolvable[{{.QualifiedTypeName}}](name)
}


// Form Layouts

func FormGrid(name string) *layout.GridResolvable[{{.QualifiedTypeName}}] {
	return layout.NewGridResolvable[{{.QualifiedTypeName}}](name)
}

func FormCard(name string) *layout.CardResolvable[{{.QualifiedTypeName}}] {
	return layout.NewCardResolvable[{{.QualifiedTypeName}}](name)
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

func Set[T types.Value](ctx *ctxPage.Field[{{.QualifiedTypeName}}], path string, values T) error {
	return ctx.SetArr(path, types.ToStringArr[T](values))
}
func Get[T types.Value](ctx *ctxPage.Field[{{.QualifiedTypeName}}], path string) (T, error) {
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


`
