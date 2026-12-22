package resources

import (
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/ref"
)

// newClearablePage is a form whose clearable input is enabled by a live
// switch, for the spec that checks a live update can turn a field's controls
// on. It is left out of the sidebar.
func newClearablePage(driver *gormdriver.GormDriver[City]) pages.IPanelPage {
	return pages.NewPanelFormPage[City]("clearable", "clearable", getClearableForm(driver)).
		Title("Clearable").
		Description("A clearable input enabled by a live switch").
		NavHidden()
}

func getClearableForm(driver *gormdriver.GormDriver[City]) *form.FormDefinitionResolvable[City] {
	return form.New[City](driver).
		Schema(
			fields.NewSwitch[City]("Featured").Live(),
			fields.NewInput[City]("Notes").
				Clearable().
				DisabledFn(func(ctx *ctxform.Field[City]) (bool, error) {
					value, _ := ctx.Get(ref.Path[string]("Featured"))
					return value != "true", nil
				}),
			// Holds a value while disabled.
			fields.NewInput[City]("Description").
				Clearable().
				DefaultValue("Harbour view").
				DisabledFn(func(ctx *ctxform.Field[City]) (bool, error) {
					value, _ := ctx.Get(ref.Path[string]("Featured"))
					return value != "true", nil
				}),
		).
		Action(func(ctx *ctxform.FormSubmit[City]) error {
			return nil
		})
}
