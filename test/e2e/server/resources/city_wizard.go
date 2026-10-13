package resources

import (
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/driver/gormdriver"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/field/layout/wizard"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/page/panel"
	panelPage "github.com/iridiumgo/iridium/core/page/panel/IPanel"
)

// getWizardForm is a guided three-step wizard on a create form that keeps
// its own footer and names its submit, as a form usually does.
func getWizardForm(driver *gormdriver.GormDriver[City]) *form.FormDefinitionResolvable[City] {
	return form.NewForm[City](driver).
		SubmitLabel("Create city").
		Schema(
			wizard.NewWizardResolvable[City]("Wizard").Schema(
				wizard.NewWizardStepResolvable[City]("Basics").Label("Basics").
					Schema(components.NewInputResolvable[City, string]("Name")),
				wizard.NewWizardStepResolvable[City]("Location").Label("Location").
					Schema(components.NewInputResolvable[City, string]("Region")),
				wizard.NewWizardStepResolvable[City]("Details").Label("Details").
					Schema(components.NewInputResolvable[City, string]("Description")),
			),
		).
		Action(func(ctx *ctxForm.FormSubmit[City]) error {
			return nil
		})
}

func newWizardPage(driver *gormdriver.GormDriver[City]) panelPage.IPanelPage {
	return panel.NewPanelFormPage[City]("wizard", "wizard", getWizardForm(driver)).
		Title("Wizard").
		NavigationHidden()
}
