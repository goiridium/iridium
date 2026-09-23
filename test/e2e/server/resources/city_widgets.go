package resources

import (
	"time"

	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/driver/gormdriver"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/page/panel"
	panelPage "github.com/iridiumgo/iridium/core/page/panel/IPanel"
)

// getWidgetsForm pairs a live text field with the Alpine-backed widgets whose
// state must survive a morph: a date picker, a multi-select, and a live radio.
func getWidgetsForm(driver *gormdriver.GormDriver[City]) *form.FormDefinitionResolvable[City] {
	return form.NewForm[City](driver).
		Schema(
			components.NewInputResolvable[City, int]("Population").
				Numeric().
				Live().
				DebounceMs(150).
				AfterStateUpdated(func(state int, ctx *ctxForm.Field[City]) (int, error) {
					if state > 0 {
						_ = ctx.Set("Description", "population set")
					}
					return state, nil
				}),
			components.NewTimeResolvable[City, time.Time]("Founded"),
			components.NewSelectResolvable[City, string]("Tags").
				Multiple().
				Options([]collections.Pair[string, string]{
					{Key: "coastal", Value: "Coastal"},
					{Key: "capital", Value: "Capital"},
					{Key: "historic", Value: "Historic"},
				}),
			components.NewRadioResolvable[City, string]("Region").
				Options([]collections.Pair[string, string]{
					{Key: "Edmonton", Value: "Edmonton"},
					{Key: "Kamloops", Value: "Kamloops"},
				}).
				Live(),
			components.NewInputResolvable[City, string]("Description"),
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
