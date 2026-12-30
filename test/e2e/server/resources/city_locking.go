package resources

import (
	"time"

	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/page/pages"
)

// newLockingPage is a form whose live radio makes the other fields read-only
// or disabled, for the specs about fields a live update locks and frees. It
// is left out of the sidebar.
func newLockingPage(driver *gormdriver.GormDriver[City]) pages.IPanelPage {
	return pages.NewPanelFormPage[City]("locking", "locking", getLockingForm(driver)).
		Title("Locking").
		Description("Fields locked by a live choice").
		NavHidden()
}

func getLockingForm(driver *gormdriver.GormDriver[City]) *form.FormDefinitionResolvable[City] {
	chosen := func(state string) func(ctx *ctxform.Field[City]) (bool, error) {
		return func(ctx *ctxform.Field[City]) (bool, error) {
			value, err := ctx.GetRawAs[string]("Region")
			return value == state, err
		}
	}
	readOnly, disabled := chosen("readonly"), chosen("disabled")
	sizes := []collections.Pair[string, string]{
		{Key: "small", Value: "Small"},
		{Key: "large", Value: "Large"},
	}
	return form.New[City](driver).
		Schema(
			fields.NewRadio[City]("Region").
				Label("The fields below are").
				Options([]collections.Pair[string, string]{
					{Key: "open", Value: "Open"},
					{Key: "readonly", Value: "Read-only"},
					{Key: "disabled", Value: "Disabled"},
				}).
				DefaultValue("open").
				Live(),
			fields.NewInput[City]("Name").
				DefaultValue("Harbour").
				ReadOnlyFn(readOnly).DisabledFn(disabled),
			fields.NewInput[City]("DataFile").
				Label("Password").
				Password().
				ReadOnlyFn(readOnly).DisabledFn(disabled),
			fields.NewSelect[City]("Notes").
				Label("Size").
				Options(sizes).
				DefaultValue("small").
				ReadOnlyFn(readOnly).DisabledFn(disabled),
			fields.NewSelect[City]("Tags").
				Label("Sizes").
				Multiple().
				Options(sizes).
				DefaultValueAs([]string{"small", "large"}).
				ReadOnlyFn(readOnly).DisabledFn(disabled),
			fields.NewRadio[City]("Description").
				Label("Shape").
				Options([]collections.Pair[string, string]{
					{Key: "round", Value: "Round"},
					{Key: "square", Value: "Square"},
				}).
				DefaultValue("round").
				ReadOnlyFn(readOnly).DisabledFn(disabled),
			fields.NewSwitch[City]("Featured").
				DefaultValue(true).
				ReadOnlyFn(readOnly).DisabledFn(disabled),
			fields.NewRange[City]("ArchivedPopulation").
				Label("Loudness").
				DefaultValue(40).
				ReadOnlyFn(readOnly).DisabledFn(disabled),
			fields.NewTime[City]("Founded").
				DefaultValue(time.Date(2020, time.March, 5, 0, 0, 0, 0, time.UTC)).
				ReadOnlyFn(readOnly).DisabledFn(disabled),
		).
		Action(func(ctx *ctxform.FormSubmit[City]) error {
			return nil
		})
}
