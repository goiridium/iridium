package resources

import (
	"time"

	"github.com/goiridium/iridium/core/context/ctxForm"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/field/components"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/page/panel"
	panelPage "github.com/goiridium/iridium/core/page/panel/IPanel"
)

// getColourForm has a live colour field, whose picks re-render the form, a
// live name that sets the colour ("ocean" picks the sea's blue), and a
// read-only colour with an upper-case default.
func getColourForm(driver *gormdriver.GormDriver[City]) *form.FormDefinitionResolvable[City] {
	return form.New[City](driver).
		Schema(
			components.NewInputResolvable[City]("Name").Live().Debounce(50*time.Millisecond).
				AfterStateUpdated(func(state string, ctx *ctxForm.Field[City]) (string, error) {
					if state == "ocean" {
						_ = ctx.Set("Notes", "#0077be")
					}
					return state, nil
				}),
			components.NewColorResolvable[City]("Notes").Label("Colour").Live().Debounce(50*time.Millisecond),
			components.NewColorResolvable[City]("Description").Label("Brand colour").
				DefaultValue("#FF8800").
				ReadOnly(),
		).
		Action(func(ctx *ctxForm.FormSubmit[City]) error {
			return nil
		})
}

func newColourPage(driver *gormdriver.GormDriver[City]) panelPage.IPanelPage {
	return panel.NewPanelFormPage[City]("colour", "colour", getColourForm(driver)).
		Title("Colour").
		NavigationHidden()
}
