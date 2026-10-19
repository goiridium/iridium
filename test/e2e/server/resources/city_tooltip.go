package resources

import (
	"github.com/iridiumgo/iridium/core/driver/gormdriver"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/page/panel"
	panelPage "github.com/iridiumgo/iridium/core/page/panel/IPanel"
	"github.com/iridiumgo/iridium/core/table"
	tableComponents "github.com/iridiumgo/iridium/core/table/column/components"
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
// the long help text.
func getCityTooltipModalTable(driver *gormdriver.GormDriver[City]) *table.TableDefinition[City] {
	return table.NewTable[City](driver).
		Columns(
			tableComponents.NewTextColumnResolvable[City]("Name"),
		).
		ClickModalForm(form.NewForm[City](driver).
			Schema(
				components.NewInputResolvable[City, string]("Name"),
				components.NewInputResolvable[City, string]("Description").
					Tooltip(longFieldTooltip),
				components.NewInputResolvable[City, string]("Notes"),
			)).
		ClickModalTitle("Describe city")
}

func newModalTooltipPage(driver *gormdriver.GormDriver[City]) panelPage.IPanelPage {
	return panel.NewPanelTablePage[City]("modal-tooltip", "modal-tooltip", getCityTooltipModalTable(driver)).
		Title("Modal Tooltip Test")
}
