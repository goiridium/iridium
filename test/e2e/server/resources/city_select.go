package resources

import (
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/page/pages"
)

var cityTagOptions = []collections.Pair[string, string]{
	collections.Option("coastal", "Coastal"),
	collections.Option("capital", "Capital"),
	collections.Option("historic", "Historic"),
	collections.Option("industrial", "Industrial"),
	collections.Option("university", "University town"),
	collections.Option("port", "Port"),
	collections.Option("mountain", "Mountain"),
	collections.Option("river", "River crossing"),
	collections.Option("tourist", "Tourist destination"),
	collections.Option("rail", "Rail hub"),
	collections.Option("festival", "Festival city"),
	collections.Option("border", "Border town"),
}

// getSingleLineSelectForm puts a single-line multiple select, holding more
// choices than fit on its row, beside an input of the standard height.
func getSingleLineSelectForm(driver *gormdriver.GormDriver[City]) *form.FormDefinitionResolvable[City] {
	return form.New[City](driver).
		SchemaColumnsFixed(2).
		Schema(
			fields.NewInput[City]("Name"),
			fields.NewSelect[City]("Tags").
				Multiple().
				SingleLine().
				Options(cityTagOptions).
				DefaultValueAs([]string{"coastal", "capital", "historic", "industrial", "university", "port", "mountain"}),
		).
		Action(func(ctx *ctxform.FormSubmit[City]) error {
			return nil
		})
}

func newSingleLineSelectPage(driver *gormdriver.GormDriver[City]) pages.IPanelPage {
	return pages.NewPanelFormPage[City]("single-line-select", "single-line-select", getSingleLineSelectForm(driver)).
		Title("Single-line Select Test")
}

var cityRegionOptions = []collections.Pair[string, string]{
	{Key: "edmonton", Value: "Edmonton"},
	{Key: "calgary", Value: "Calgary"},
	{Key: "red-deer", Value: "Red Deer"},
	{Key: "kamloops", Value: "Kamloops"},
	{Key: "banff", Value: "Banff"},
}

var cityLogoOptions = []collections.Pair[string, string]{
	{Key: "round", Value: "Round"},
	{Key: "square", Value: "Square"},
	{Key: "shield", Value: "Shield"},
	{Key: "star", Value: "Star"},
}

// getKeyboardSelectForm holds the selects the keyboard spec drives: a
// searchable select that can't be cleared, with an option chosen, and a select
// without a search box and nothing chosen.
func getKeyboardSelectForm(driver *gormdriver.GormDriver[City]) *form.FormDefinitionResolvable[City] {
	return form.New[City](driver).
		Schema(
			fields.NewInput[City]("Name"),
			fields.NewSelect[City]("Region").
				Searchable().
				Options(cityRegionOptions).
				DefaultValue("calgary"),
			fields.NewSelect[City]("Logo").
				Options(cityLogoOptions),
		).
		Action(func(ctx *ctxform.FormSubmit[City]) error {
			return nil
		})
}

func newKeyboardSelectPage(driver *gormdriver.GormDriver[City]) pages.IPanelPage {
	return pages.NewPanelFormPage[City]("keyboard-select", "keyboard-select", getKeyboardSelectForm(driver)).
		Title("Keyboard Select Test")
}
