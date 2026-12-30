package resources

import (
	"github.com/a-h/templ"

	"github.com/goiridium/iridium/core/blocks"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/field/layout/tabs"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/table/column/columns"
	"github.com/goiridium/iridium/core/table/filters"
)

// newTabsPage has the tabs the keyboard specs move between: a form's, one of
// them disabled and one holding a vertical container of its own, and those of
// the page and its sub-pages. The first sub-page is a table with a tab filter,
// on page one of three.
func newTabsPage(driver *gormdriver.GormDriver[City]) pages.IPanelPage {
	sections := form.New[City](driver).
		Schema(
			tabs.NewTabContainer[City]("Sections").Schema(
				tabs.NewTab[City]("Basics").Schema(fields.NewInput[City]("Name")),
				tabs.NewTab[City]("Closed").Schema(fields.NewInput[City]("Notes")).Disabled(),
				tabs.NewTab[City]("Place").Schema(
					tabs.NewTabContainer[City]("Facts").Aside().Schema(
						tabs.NewTab[City]("Area").Schema(fields.NewInput[City]("Region")),
						tabs.NewTab[City]("People").Schema(fields.NewInput[City]("Population").Number()),
					),
				),
				tabs.NewTab[City]("More").Schema(fields.NewInput[City]("Description")),
			),
		).
		Action(func(*ctxform.FormSubmit[City]) error { return nil })
	filtered := table.New[City](driver).
		Columns(columns.NewText[City]("Name")).
		Filters(
			filters.NewTab[City]("Region").Tabs([]collections.Pair[string, string]{
				{Key: "Edmonton", Value: "Edmonton"},
				{Key: "Kamloops", Value: "Kamloops"},
				{Key: "Red Deer", Value: "Red Deer"},
			}).AboveTable(),
		).
		PerPage(5)
	return pages.NewPanelFormPage[City]("tabs", "tabs", sections).
		Title("Tabs").
		NavHidden().
		SubPages(
			pages.NewPanelTablePage[City]("filtered", "filtered", filtered).Title("Filtered").NavHidden(),
			pages.NewCustomPanelPage("empty", "empty").Title("Empty").NavHidden(),
		)
}

// newTabButtonsPage shows two strips of tab buttons with the same tabs.
func newTabButtonsPage() pages.IPanelPage {
	strip := blocks.NewTabButtonsConcrete().Options([]collections.Pair[string, string]{
		{Key: "day", Value: "Day"},
		{Key: "week", Value: "Week"},
	})
	return pages.NewCustomPanelPage("tab-buttons", "tab-buttons").
		Title("Tab buttons").
		NavHidden().
		Content(templ.Join(strip.Component(), strip.Component()))
}
