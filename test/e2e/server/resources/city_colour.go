package resources

import (
	"time"

	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/ref"
)

// getColourForm has a live colour field, whose picks re-render the form, a
// live name that sets the colour ("ocean" picks the sea's blue), and a
// read-only colour with an upper-case default.
func getColourForm(driver *gormdriver.GormDriver[City]) *form.FormDefinitionResolvable[City] {
	return form.New[City](driver).
		Schema(
			fields.NewInput[City]("Name").Live().Debounce(50*time.Millisecond).
				AfterStateUpdated(func(state string, ctx *ctxform.Field[City]) (string, error) {
					if state == "ocean" {
						_ = ctx.Set(ref.Path[string]("Notes"), "#0077be")
					}
					return state, nil
				}),
			fields.NewColor[City]("Notes").Label("Colour").Live().Debounce(50*time.Millisecond),
			fields.NewColor[City]("Description").Label("Brand colour").
				DefaultValue("#FF8800").
				ReadOnly(),
		).
		Action(func(ctx *ctxform.FormSubmit[City]) error {
			return nil
		})
}

func newColourPage(driver *gormdriver.GormDriver[City]) pages.IPanelPage {
	return pages.NewPanelFormPage[City]("colour", "colour", getColourForm(driver)).
		Title("Colour").
		NavHidden()
}
