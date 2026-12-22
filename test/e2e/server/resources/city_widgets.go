package resources

import (
	"time"

	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/ref"
)

// getWidgetsForm pairs a live text field with the Alpine-backed widgets whose
// state must survive a morph: a date picker, a multi-select, and a live radio.
func getWidgetsForm(driver *gormdriver.GormDriver[City]) *form.FormDefinitionResolvable[City] {
	return form.New[City](driver).
		Schema(
			fields.NewInput[City]("Population").
				Numeric().
				Live().
				Debounce(150*time.Millisecond).
				AfterStateUpdatedAs(func(state int, ctx *ctxform.Field[City]) (int, error) {
					if state > 0 {
						_ = ctx.Set(ref.Path[string]("Description"), "population set")
					}
					return state, nil
				}),
			fields.NewTime[City]("Founded"),
			fields.NewSelect[City]("Tags").
				Multiple().
				Options([]collections.Pair[string, string]{
					collections.Option("coastal", "Coastal"),
					collections.Option("capital", "Capital"),
					collections.Option("historic", "Historic"),
				}),
			fields.NewRadio[City]("Region").
				Options([]collections.Pair[string, string]{
					collections.Option("Edmonton", "Edmonton"),
					collections.Option("Kamloops", "Kamloops"),
				}).
				Live(),
			fields.NewInput[City]("Description"),
		).
		Action(func(ctx *ctxform.FormSubmit[City]) error {
			return nil
		})
}

func newWidgetsPage(driver *gormdriver.GormDriver[City]) pages.IPanelPage {
	return pages.NewPanelFormPage[City]("widgets", "widgets", getWidgetsForm(driver)).
		Title("Widgets Test").
		Description("Exercises Alpine-backed fields under latency")
}
