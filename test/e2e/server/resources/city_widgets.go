package resources

import (
	"time"

	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxForm"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/field/components"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/page/panel"
	panelPage "github.com/goiridium/iridium/core/page/panel/IPanel"
)

// getWidgetsForm pairs a live text field with the Alpine-backed widgets whose
// state must survive a morph: a date picker, a multi-select, and a live radio.
func getWidgetsForm(driver *gormdriver.GormDriver[City]) *form.FormDefinitionResolvable[City] {
	return form.New[City](driver).
		Schema(
			components.NewInputResolvable[City]("Population").
				Numeric().
				Live().
				Debounce(150*time.Millisecond).
				AfterStateUpdatedAs(func(state int, ctx *ctxForm.Field[City]) (int, error) {
					if state > 0 {
						_ = ctx.Set("Description", "population set")
					}
					return state, nil
				}),
			components.NewTimeResolvable[City]("Founded"),
			components.NewSelectResolvable[City]("Tags").
				Multiple().
				Options([]collections.Pair[string, string]{
					collections.Option("coastal", "Coastal"),
					collections.Option("capital", "Capital"),
					collections.Option("historic", "Historic"),
				}),
			components.NewRadioResolvable[City]("Region").
				Options([]collections.Pair[string, string]{
					collections.Option("Edmonton", "Edmonton"),
					collections.Option("Kamloops", "Kamloops"),
				}).
				Live(),
			components.NewInputResolvable[City]("Description"),
		).
		Action(func(ctx *ctxForm.FormSubmit[City]) error {
			return nil
		})
}

func newWidgetsPage(driver *gormdriver.GormDriver[City]) panelPage.IPanelPage {
	return panel.NewPanelFormPage[City]("widgets", "widgets", getWidgetsForm(driver)).
		Title("Widgets Test").
		Description("Exercises Alpine-backed fields under latency")
}
