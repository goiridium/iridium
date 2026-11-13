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
			components.NewInputResolvable[City]("Name"),
			components.NewSelectResolvable[City]("Tags").
				Multiple().
				SingleLine().
				Options(cityTagOptions).
				DefaultValueAs([]string{"coastal", "capital", "historic", "industrial", "university", "port", "mountain"}),
		).
		Action(func(ctx *ctxForm.FormSubmit[City]) error {
			return nil
		})
}

func newSingleLineSelectPage(driver *gormdriver.GormDriver[City]) panelPage.IPanelPage {
	return panel.NewPanelFormPage[City]("single-line-select", "single-line-select", getSingleLineSelectForm(driver)).
		Title("Single-line Select Test")
}
