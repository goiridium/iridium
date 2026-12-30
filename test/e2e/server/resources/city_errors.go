package resources

import (
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/field/layout/tabs"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/rules"
)

// newErrorsPage is a form whose required fields sit in different tabs, so a
// refused save has to open one to show what is wrong. Its Description, in the
// third, sends live updates.
func newErrorsPage(driver *gormdriver.GormDriver[City]) pages.IPanelPage {
	city := form.New[City](driver).
		Schema(
			tabs.NewTabContainer[City]("Sections").Schema(
				tabs.NewTab[City]("Basics").Schema(fields.NewInput[City]("Name").Required()),
				tabs.NewTab[City]("Location").Schema(fields.NewInput[City]("Region").Required()),
				tabs.NewTab[City]("Notes").Schema(fields.NewInput[City]("Description").Live()),
			),
		).
		Action(func(*ctxform.FormSubmit[City]) error { return nil })
	return pages.NewPanelFormPage[City]("errors", "errors", city).
		Title("Errors in tabs").
		NavHidden()
}

// newManyErrorsPage is a form with a field that "ab1" breaks three rules of,
// so a refused save lists its errors.
func newManyErrorsPage(driver *gormdriver.GormDriver[City]) pages.IPanelPage {
	city := form.New[City](driver).
		Schema(fields.NewInput[City]("Name").Rules(rules.Alpha(), rules.Uppercase(), rules.StartsWith("IR"))).
		Action(func(*ctxform.FormSubmit[City]) error { return nil })
	return pages.NewPanelFormPage[City]("many-errors", "many-errors", city).
		Title("Many errors").
		NavHidden()
}
