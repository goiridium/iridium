package resources

import (
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/page/pages"
)

// newLongValuesPage is a form for the specs about values their field has to
// make room for: numbers pasted from the text beside them with a minus no
// number box takes, and options longer than the window is wide.
func newLongValuesPage(driver *gormdriver.GormDriver[City]) pages.IPanelPage {
	return pages.NewPanelFormPage[City]("values", "values", getLongValuesForm(driver)).
		Title("Values").
		NavHidden()
}

var cityDistrictOptions = []collections.Pair[string, string]{
	collections.Option("centre", "Centre"),
	collections.Option("east", "East of the river, from the old railway bridge to the university hospital, with the islands, the harbour and the market square, but without the villages that joined the city after the last boundary change"),
	collections.Option("code", "DISTRICT-WITHOUT-A-NAME-0123456789-0123456789-0123456789-0123456789-0123456789-0123456789-0123456789"),
}

func getLongValuesForm(driver *gormdriver.GormDriver[City]) *form.FormDefinitionResolvable[City] {
	return form.New[City](driver).
		Schema(
			fields.NewInput[City]("Name"),
			fields.NewInput[City]("Balance").Number(),
			fields.NewSelect[City]("Region").
				Options(cityDistrictOptions),
		).
		Action(func(ctx *ctxform.FormSubmit[City]) error {
			return nil
		})
}
