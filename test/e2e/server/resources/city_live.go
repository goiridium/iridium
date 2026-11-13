package resources

import (
	"strings"
	"time"

	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxForm"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/field/components"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/page/panel"
	panelPage "github.com/goiridium/iridium/core/page/panel/IPanel"
)

// getLiveForm exercises the form-state coordinator across every live
// request policy: a locking switch, a replacing debounced input, a locking
// select, a plain select, a plain field, and a field whose visibility
// follows the switch.
func getLiveForm(driver *gormdriver.GormDriver[City]) *form.FormDefinitionResolvable[City] {
	return form.New[City](driver).
		Schema(
			components.NewInputResolvable[City]("Name"),
			components.NewSwitchResolvable[City]("Featured").Live(),
			components.NewInputResolvable[City]("Notes").
				HiddenFn(func(ctx *ctxForm.Field[City]) bool {
					value, _ := ctx.Get("Featured")
					return value != "true"
				}),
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
			components.NewSelectResolvable[City]("Region").
				Options([]collections.Pair[string, string]{
					collections.Option("Edmonton", "Edmonton"),
					collections.Option("Red Deer", "Red Deer"),
					collections.Option("Kamloops", "Kamloops"),
				}).
				Live(),
			components.NewInputResolvable[City]("Description"),
			components.NewSelectResolvable[City]("Logo").
				Options([]collections.Pair[string, string]{
					collections.Option("round", "Round"),
					collections.Option("square", "Square"),
				}),
		).
		Action(func(ctx *ctxForm.FormSubmit[City]) error {
			return nil
		})
}

// getLivePasswordForm puts a password beside a live field. The server never
// renders a password back, so the one the user typed has to survive the live
// update's re-render.
func getLivePasswordForm(driver *gormdriver.GormDriver[City]) *form.FormDefinitionResolvable[City] {
	return form.New[City](driver).
		Schema(
			components.NewInputResolvable[City]("Name").Live().Debounce(50*time.Millisecond),
			components.NewInputResolvable[City]("Notes").Password(),
		).
		Action(func(ctx *ctxForm.FormSubmit[City]) error {
			return nil
		})
}

// getLiveRangeForm puts a live date range beside a field its
// AfterStateUpdated fills with the days it received, so a test can see what a
// live request committed.
func getLiveRangeForm(driver *gormdriver.GormDriver[City]) *form.FormDefinitionResolvable[City] {
	return form.New[City](driver).
		Schema(
			components.NewTimeResolvable[City]("Period").
				Range().
				Live().
				AfterStateUpdatedAs(func(state []time.Time, ctx *ctxForm.Field[City]) ([]time.Time, error) {
					days := make([]string, len(state))
					for i, day := range state {
						days[i] = day.Format(time.DateOnly)
					}
					_ = ctx.Set("Description", strings.Join(days, ","))
					return state, nil
				}),
			components.NewInputResolvable[City]("Description"),
		).
		Action(func(ctx *ctxForm.FormSubmit[City]) error {
			return nil
		})
}

func newLiveRangePage(driver *gormdriver.GormDriver[City]) panelPage.IPanelPage {
	return panel.NewPanelFormPage[City]("live-range", "live-range", getLiveRangeForm(driver)).
		Title("Live Range").
		NavigationHidden()
}

func newLivePasswordPage(driver *gormdriver.GormDriver[City]) panelPage.IPanelPage {
	return panel.NewPanelFormPage[City]("live-password", "live-password", getLivePasswordForm(driver)).
		Title("Live Password").
		NavigationHidden()
}

func newLivePage(driver *gormdriver.GormDriver[City]) panelPage.IPanelPage {
	return panel.NewPanelFormPage[City]("live", "live", getLiveForm(driver)).
		Title("Live Test").
		Description("Exercises live requests under latency")
}
