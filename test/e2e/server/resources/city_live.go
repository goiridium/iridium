package resources

import (
	"strings"
	"time"

	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/driver/gormdriver"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/page/panel"
	panelPage "github.com/iridiumgo/iridium/core/page/panel/IPanel"
)

// getLiveForm exercises the form-state coordinator across every live
// request policy: a locking switch, a replacing debounced input, a locking
// select, a plain select, a plain field, and a field whose visibility
// follows the switch.
func getLiveForm(driver *gormdriver.GormDriver[City]) *form.FormDefinitionResolvable[City] {
	return form.NewForm[City](driver).
		Schema(
			components.NewInputResolvable[City, string]("Name"),
			components.NewSwitchResolvable[City, bool]("Featured").Live(),
			components.NewInputResolvable[City, string]("Notes").
				HiddenFn(func(ctx *ctxForm.Field[City]) bool {
					value, _ := ctx.Get("Featured")
					return value != "true"
				}),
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
			components.NewSelectResolvable[City, string]("Region").
				Options([]collections.Pair[string, string]{
					{Key: "Edmonton", Value: "Edmonton"},
					{Key: "Red Deer", Value: "Red Deer"},
					{Key: "Kamloops", Value: "Kamloops"},
				}).
				Live(),
			components.NewInputResolvable[City, string]("Description"),
			components.NewSelectResolvable[City, string]("Logo").
				Options([]collections.Pair[string, string]{
					{Key: "round", Value: "Round"},
					{Key: "square", Value: "Square"},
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
	return form.NewForm[City](driver).
		Schema(
			components.NewInputResolvable[City, string]("Name").Live().DebounceMs(50),
			components.NewInputResolvable[City, string]("Notes").Password(),
		).
		Action(func(ctx *ctxForm.FormSubmit[City]) error {
			return nil
		})
}

// getLiveRangeForm puts a live date range beside a field its
// AfterStateUpdated fills with the days it received, so a test can see what a
// live request committed.
func getLiveRangeForm(driver *gormdriver.GormDriver[City]) *form.FormDefinitionResolvable[City] {
	return form.NewForm[City](driver).
		Schema(
			components.NewTimeResolvable[City, time.Time]("Period").
				Range().
				Live().
				AfterStateUpdated(func(state []time.Time, ctx *ctxForm.Field[City]) ([]time.Time, error) {
					days := make([]string, len(state))
					for i, day := range state {
						days[i] = day.Format(time.DateOnly)
					}
					_ = ctx.Set("Description", strings.Join(days, ","))
					return state, nil
				}),
			components.NewInputResolvable[City, string]("Description"),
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
