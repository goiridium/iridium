package resources

import (
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/driver/gormdriver"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/page/panel"
	panelPage "github.com/iridiumgo/iridium/core/page/panel/IPanel"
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
