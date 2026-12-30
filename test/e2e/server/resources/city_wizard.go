package resources

import (
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/field/layout/wizard"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/page/pages"
)

// getWizardForm is a guided three-step wizard on a create form that keeps
// its own footer and names its submit, as a form usually does. Its last step
// takes a file, for the spec that has a save wait for an upload.
func getWizardForm(driver *gormdriver.GormDriver[City]) *form.FormDefinitionResolvable[City] {
	return form.New[City](driver).
		SubmitLabel("Create city").
		Schema(
			wizard.NewWizard[City]("Wizard").Schema(
				wizard.NewWizardStep[City]("Basics").Label("Basics").
					Schema(fields.NewInput[City]("Name")),
				wizard.NewWizardStep[City]("Location").Label("Location").
					Schema(fields.NewInput[City]("Region")),
				wizard.NewWizardStep[City]("Details").Label("Details").
					Schema(
						fields.NewInput[City]("Description"),
						fields.NewFileUpload[City]("Logo").Path("city_logos"),
					),
			),
		).
		Action(func(ctx *ctxform.FormSubmit[City]) error {
			return nil
		})
}

func newWizardPage(driver *gormdriver.GormDriver[City]) pages.IPanelPage {
	return pages.NewPanelFormPage[City]("wizard", "wizard", getWizardForm(driver)).
		Title("Wizard").
		NavHidden()
}
