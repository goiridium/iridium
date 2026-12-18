package resources

import (
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/field/layout/repeater"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/table/column/columns"
	"github.com/goiridium/iridium/core/table/tableactions"
)

// getCreateAnotherForm creates a city and stays on its page, for the spec
// that checks such a form is fresh after a save. It has one field of each
// kind whose value the browser or an Alpine component holds. A few start with
// a default, so a fresh form is more than blank fields.
func getCreateAnotherForm(driver *gormdriver.GormDriver[City]) *form.FormDefinitionResolvable[City] {
	return form.New[City](driver).
		WarnOnUnsavedChanges().
		Schema(
			fields.NewInput[City]("Name").Required().Clearable(),
			fields.NewInput[City]("Population").Number(),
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
