package resources

import (
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/field/layout/repeater"
	"github.com/goiridium/iridium/core/field/layout/wizard"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/table/column/columns"
	"github.com/goiridium/iridium/core/table/tableactions"
)

// getCreateAnotherForm creates a city and stays on its page, for the spec
// that checks such a form is fresh after a save. It has one field of each
// kind whose value the browser or an Alpine component holds. A few start with
// a default, so a fresh form is more than blank fields. Population is live,
// for a request made while the fresh form loads.
func getCreateAnotherForm(driver *gormdriver.GormDriver[City]) *form.FormDefinitionResolvable[City] {
	return form.New[City](driver).
		WarnOnUnsavedChanges().
		Schema(
			fields.NewInput[City]("Name").Required().Clearable(),
			fields.NewInput[City]("Population").Number().Live(),
			fields.NewTextArea[City]("Description"),
			fields.NewInput[City]("Notes").Label("Password").Password(),
			fields.NewSelect[City]("Region").
				Native().
				Options(cityRegionOptions).
				DefaultValue("calgary"),
			fields.NewRadio[City]("Logo").
				Label("Shape").
				Options(cityLogoOptions),
			fields.NewSwitch[City]("Featured"),
			fields.NewRange[City]("ArchivedPopulation").
				Label("Share").
				Max(100).
				DefaultValue(20),
			fields.NewColor[City]("DataFile").
				Label("Colour").
				DefaultValue("#ff8800"),
			fields.NewTime[City]("Founded"),
			// Min(0): a city can be saved with only its name.
			fields.NewSelect[City]("Tags").
				Multiple().
				Min(0).
				Options(cityTagOptions),
			repeater.NewKeyValue[City]("Attributes"),
		).
		Action(func(ctx *ctxform.FormSubmit[City]) error {
			_, err := ctx.Save()
			return err
		})
}

// newCreateAnotherPage reloads its page after a save, as a form does by
// default.
func newCreateAnotherPage(driver *gormdriver.GormDriver[City]) pages.IPanelPage {
	return pages.NewPanelFormPage[City]("create-another", "create-another", getCreateAnotherForm(driver)).
		Title("Create another").
		NavHidden()
}

// newCreateInPlacePage answers a save with the form itself.
func newCreateInPlacePage(driver *gormdriver.GormDriver[City]) pages.IPanelPage {
	return pages.NewPanelFormPage[City]("create-in-place", "create-in-place", getCreateAnotherForm(driver).RerenderAfterSubmit()).
		Title("Create in place").
		NavHidden()
}

// newCreateInModalPage keeps the form's modal open after a save.
func newCreateInModalPage(driver *gormdriver.GormDriver[City]) pages.IPanelPage {
	cities := table.New[City](driver).
		Columns(columns.NewText[City]("Name")).
		HeaderActions(
			tableactions.NewHeaderAction[City]("add-cities").
				Label("Add cities").
				ModalForm(getCreateAnotherForm(driver).
					Operation(enum.FormOperationCreate.String()).
					RerenderAfterSubmit()),
		)
	return pages.NewPanelTablePage[City]("create-in-modal", "create-in-modal", cities).
		Title("Create in a modal").
		NavHidden()
}

// getStepsForm puts a city's fields on the steps of a guided wizard and saves
// the city, for the specs that check which step a form shows after a save.
func getStepsForm(driver *gormdriver.GormDriver[City]) *form.FormDefinitionResolvable[City] {
	return form.New[City](driver).
		Schema(
			wizard.NewWizard[City]("Wizard").Schema(
				wizard.NewWizardStep[City]("Basics").Label("Basics").
					Schema(fields.NewInput[City]("Name").Required()),
				wizard.NewWizardStep[City]("Location").Label("Location").
					Schema(fields.NewSelect[City]("Region").
						Native().
						Options(cityRegionOptions).
						DefaultValue("calgary")),
				wizard.NewWizardStep[City]("Details").Label("Details").
					Schema(fields.NewTextArea[City]("Description")),
			),
		).
		Action(func(ctx *ctxform.FormSubmit[City]) error {
			_, err := ctx.Save()
			return err
		})
}

// newCreateStepsPage reloads its page after a save.
func newCreateStepsPage(driver *gormdriver.GormDriver[City]) pages.IPanelPage {
	return pages.NewPanelFormPage[City]("create-steps", "create-steps", getStepsForm(driver)).
		Title("Create in steps").
		NavHidden()
}

// newCreateStepsInPlacePage answers a save with the form itself.
func newCreateStepsInPlacePage(driver *gormdriver.GormDriver[City]) pages.IPanelPage {
	return pages.NewPanelFormPage[City]("create-steps-in-place", "create-steps-in-place", getStepsForm(driver).RerenderAfterSubmit()).
		Title("Create in steps in place").
		NavHidden()
}

// newCreateStepsInModalPage keeps the wizard's modal open after a save.
func newCreateStepsInModalPage(driver *gormdriver.GormDriver[City]) pages.IPanelPage {
	cities := table.New[City](driver).
		Columns(columns.NewText[City]("Name")).
		HeaderActions(
			tableactions.NewHeaderAction[City]("add-cities-in-steps").
				Label("Add cities").
				ModalForm(getStepsForm(driver).
					Operation(enum.FormOperationCreate.String()).
					RerenderAfterSubmit()),
		)
	return pages.NewPanelTablePage[City]("create-steps-in-modal", "create-steps-in-modal", cities).
		Title("Create in steps in a modal").
		NavHidden()
}

// newEditStepsPage edits a city on the same wizard, and reloads its page
// after a save.
func newEditStepsPage(driver *gormdriver.GormDriver[City]) pages.IPanelPage {
	return pages.NewPanelFormRecordPage[City]("edit-steps", "{id}/edit-steps", getStepsForm(driver)).
		Title("Edit in steps").
		NavHidden()
}
