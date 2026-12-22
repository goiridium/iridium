package resources

import (
	"strings"
	"time"

	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/ref"
)

// getLiveForm exercises the form-state coordinator across every live
// request policy: a locking switch, a replacing debounced input, a locking
// select, a plain select, a plain field, and a field whose visibility
// follows the switch.
func getLiveForm(driver *gormdriver.GormDriver[City]) *form.FormDefinitionResolvable[City] {
	return form.New[City](driver).
		Schema(
			fields.NewInput[City]("Name"),
			fields.NewSwitch[City]("Featured").Live(),
			fields.NewInput[City]("Notes").
				HiddenFn(func(ctx *ctxform.Field[City]) (bool, error) {
					value, _ := ctx.Get(ref.Path[string]("Featured"))
					return value != "true", nil
				}),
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
			fields.NewSelect[City]("Region").
				Options([]collections.Pair[string, string]{
					collections.Option("Edmonton", "Edmonton"),
					collections.Option("Red Deer", "Red Deer"),
					collections.Option("Kamloops", "Kamloops"),
				}).
				Live(),
			fields.NewInput[City]("Description"),
			fields.NewSelect[City]("Logo").
				Options([]collections.Pair[string, string]{
					collections.Option("round", "Round"),
					collections.Option("square", "Square"),
				}),
		).
		Action(func(ctx *ctxform.FormSubmit[City]) error {
			return nil
		})
}

// getLivePasswordForm puts a password beside a live field. The server never
// renders a password back, so the one the user typed has to survive the live
// update's re-render.
func getLivePasswordForm(driver *gormdriver.GormDriver[City]) *form.FormDefinitionResolvable[City] {
	return form.New[City](driver).
		Schema(
			fields.NewInput[City]("Name").Live().Debounce(50*time.Millisecond),
			fields.NewInput[City]("Notes").Password(),
		).
		Action(func(ctx *ctxform.FormSubmit[City]) error {
			return nil
		})
}

// getLiveRangeForm puts a live date range beside a field its
// AfterStateUpdated fills with the days it received, so a test can see what a
// live request committed.
func getLiveRangeForm(driver *gormdriver.GormDriver[City]) *form.FormDefinitionResolvable[City] {
	return form.New[City](driver).
		Schema(
			fields.NewTime[City]("Period").
				Range().
				Live().
				AfterStateUpdatedAs(func(state []time.Time, ctx *ctxform.Field[City]) ([]time.Time, error) {
					days := make([]string, len(state))
					for i, day := range state {
						days[i] = day.Format(time.DateOnly)
					}
					_ = ctx.Set(ref.Path[string]("Description"), strings.Join(days, ","))
					return state, nil
				}),
			fields.NewInput[City]("Description"),
		).
		Action(func(ctx *ctxform.FormSubmit[City]) error {
			return nil
		})
}

func newLiveRangePage(driver *gormdriver.GormDriver[City]) pages.IPanelPage {
	return pages.NewPanelFormPage[City]("live-range", "live-range", getLiveRangeForm(driver)).
		Title("Live Range").
		NavHidden()
}

func newLivePasswordPage(driver *gormdriver.GormDriver[City]) pages.IPanelPage {
	return pages.NewPanelFormPage[City]("live-password", "live-password", getLivePasswordForm(driver)).
		Title("Live Password").
		NavHidden()
}

func newLivePage(driver *gormdriver.GormDriver[City]) pages.IPanelPage {
	return pages.NewPanelFormPage[City]("live", "live", getLiveForm(driver)).
		Title("Live Test").
		Description("Exercises live requests under latency")
}
