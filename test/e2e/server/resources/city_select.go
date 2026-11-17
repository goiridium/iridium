package resources

import (
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxForm"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/field/components"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/page/panel"
	panelPage "github.com/goiridium/iridium/core/page/panel/IPanel"
)

var cityTagOptions = []collections.Pair[string, string]{
	{Key: "coastal", Value: "Coastal"},
	{Key: "capital", Value: "Capital"},
	{Key: "historic", Value: "Historic"},
	{Key: "industrial", Value: "Industrial"},
	{Key: "university", Value: "University town"},
	{Key: "port", Value: "Port"},
	{Key: "mountain", Value: "Mountain"},
	{Key: "river", Value: "River crossing"},
	{Key: "tourist", Value: "Tourist destination"},
	{Key: "rail", Value: "Rail hub"},
	{Key: "festival", Value: "Festival city"},
	{Key: "border", Value: "Border town"},
}

// getSingleLineSelectForm puts a single-line multiple select, holding more
// choices than fit on its row, beside an input of the standard height.
func getSingleLineSelectForm(driver *gormdriver.GormDriver[City]) *form.FormDefinitionResolvable[City] {
	return form.NewForm[City](driver).
		SchemaColumnsFixed(2).
		Schema(
			components.NewInputResolvable[City, string]("Name"),
			components.NewSelectResolvable[City, string]("Tags").
				Multiple().
				SingleLine().
				Options(cityTagOptions).
				DefaultValue([]string{"coastal", "capital", "historic", "industrial", "university", "port", "mountain"}),
		).
		Action(func(ctx *ctxForm.FormSubmit[City]) error {
			return nil
		})
}

func newSingleLineSelectPage(driver *gormdriver.GormDriver[City]) panelPage.IPanelPage {
	return panel.NewPanelFormPage[City]("single-line-select", "single-line-select", getSingleLineSelectForm(driver)).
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
	return form.NewForm[City](driver).
		Schema(
			components.NewInputResolvable[City, string]("Name"),
			components.NewSelectResolvable[City, string]("Region").
				Searchable().
				Options(cityRegionOptions).
				DefaultValue("calgary"),
			components.NewSelectResolvable[City, string]("Logo").
				Options(cityLogoOptions),
		).
		Action(func(ctx *ctxForm.FormSubmit[City]) error {
			return nil
		})
}

func newKeyboardSelectPage(driver *gormdriver.GormDriver[City]) panelPage.IPanelPage {
	return panel.NewPanelFormPage[City]("keyboard-select", "keyboard-select", getKeyboardSelectForm(driver)).
		Title("Keyboard Select Test")
}
