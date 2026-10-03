package resources

import (
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/driver/gormdriver"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/page/panel"
	panelPage "github.com/iridiumgo/iridium/core/page/panel/IPanel"
)

// newClearablePage is a form whose clearable input is enabled by a live
// switch, for the spec that checks a live update can turn a field's controls
// on. It is left out of the sidebar.
func newClearablePage(driver *gormdriver.GormDriver[City]) panelPage.IPanelPage {
	return panel.NewPanelFormPage[City]("clearable", "clearable", getClearableForm(driver)).
		Title("Clearable").
		Description("A clearable input enabled by a live switch").
		NavigationHidden()
}

func getClearableForm(driver *gormdriver.GormDriver[City]) *form.FormDefinitionResolvable[City] {
	return form.NewForm[City](driver).
		Schema(
			components.NewSwitchResolvable[City, bool]("Featured").Live(),
			components.NewInputResolvable[City, string]("Notes").
				Clearable().
				DisabledFn(func(ctx *ctxForm.Field[City]) bool {
					value, _ := ctx.Get("Featured")
					return value != "true"
				}),
			// Holds a value while disabled.
			components.NewInputResolvable[City, string]("Description").
				Clearable().
				DefaultValue("Harbour view").
				DisabledFn(func(ctx *ctxForm.Field[City]) bool {
					value, _ := ctx.Get("Featured")
					return value != "true"
				}),
		).
		Action(func(ctx *ctxForm.FormSubmit[City]) error {
			return nil
		})
}
