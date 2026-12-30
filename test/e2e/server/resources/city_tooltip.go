package resources

import (
	"github.com/goiridium/iridium/core/action/actions"
	"github.com/goiridium/iridium/core/context/ctxtable"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/rules"
	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/table/column/columns"
	"github.com/goiridium/iridium/core/table/tableactions"
)

// longFieldTooltip is help text taller than the room above or below its field
// in a short modal form.
const longFieldTooltip = "Describe the city for the public listing. Mention its founding, its main " +
	"industries, how many neighbourhoods it has and anything a visitor should know before " +
	"arriving: transit, seasonal events, accessibility of the downtown core, parking, the " +
	"busiest months and where to find the visitor centre. Keep it under three paragraphs; " +
	"longer text is cut off in the mobile listing and in the printed guide. Avoid prices and " +
	"opening hours, which change too often to keep current here, and link to the city's own " +
	"site for anything else. The regional office reviews the listing before it is published, " +
	"usually within two working days. Write for someone who has never visited: say which " +
	"neighbourhoods are walkable, where the main stations are and how long the trip from the " +
	"airport takes. Give festivals and events by month rather than by date, since dates move " +
	"from year to year."

// getCityTooltipModalTable opens a short form in a modal; its middle field has
// the long help text, and its last three rules that "ab1" breaks.
func getCityTooltipModalTable(driver *gormdriver.GormDriver[City]) *table.TableDefinition[City] {
	return table.New[City](driver).
		Columns(
			columns.NewText[City]("Name"),
		).
		ClickModalForm(form.New[City](driver).
			Schema(
				fields.NewInput[City]("Name"),
				fields.NewInput[City]("Description").
					Tooltip(longFieldTooltip),
				fields.NewInput[City]("Notes").
					Rules(rules.Alpha(), rules.Uppercase(), rules.StartsWith("IR")),
			)).
		ClickModalTitle("Describe city")
}

func newModalTooltipPage(driver *gormdriver.GormDriver[City]) pages.IPanelPage {
	return pages.NewPanelTablePage[City]("modal-tooltip", "modal-tooltip", getCityTooltipModalTable(driver)).
		Title("Modal Tooltip Test")
}

// getCityMenuTooltipTable gives each row a menu whose items have the long help
// text. A row's menu opens at the right edge of the window.
func getCityMenuTooltipTable(driver *gormdriver.GormDriver[City]) *table.TableDefinition[City] {
	item := func(key, label string) *actions.MenuActionResolvable[*ctxtable.TableRowAction[City], City] {
		return actions.NewMenuAction[*ctxtable.TableRowAction[City], City](key).
			Label(label).
			Tooltip(longFieldTooltip).
			Callback(func(ctx *ctxtable.TableRowAction[City]) error { return nil })
	}
	return table.New[City](driver).
		Columns(
			columns.NewText[City]("Name"),
		).
		GroupedActions(tableactions.NewRowGroupedActions[City]().MenuActions(
			item("pin", "Pin"), item("share", "Share"), item("archive", "Archive"),
		))
}

func newMenuTooltipPage(driver *gormdriver.GormDriver[City]) pages.IPanelPage {
	return pages.NewPanelTablePage[City]("menu-tooltip", "menu-tooltip", getCityMenuTooltipTable(driver)).
		Title("Menu Tooltip Test")
}
