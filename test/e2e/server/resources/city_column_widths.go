package resources

import (
	"github.com/goiridium/iridium/core/context/ctxtable"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/table/column/columns"
	tableconfig "github.com/goiridium/iridium/core/table/config"
	"github.com/goiridium/iridium/core/table/tableactions"
)

// newColumnWidthsPage is a full-width table for the column width specs: three
// resizable columns of short values, so the table has room to spare, a row
// action, and five rows a page, so the next page brings other content. It is
// left out of the sidebar so the navigation specs see the same links as before.
func newColumnWidthsPage(driver *gormdriver.GormDriver[City]) pages.IPanelPage {
	return newColumnWidthsDensityPage(driver, "column-widths", "widths", tableconfig.TableDensityDefault)
}

// The same table at the dense densities, which pad their cells differently.
func newCompactColumnWidthsPage(driver *gormdriver.GormDriver[City]) pages.IPanelPage {
	return newColumnWidthsDensityPage(driver, "column-widths-compact", "widths-compact", tableconfig.TableDensityCompact)
}

func newMiniColumnWidthsPage(driver *gormdriver.GormDriver[City]) pages.IPanelPage {
	return newColumnWidthsDensityPage(driver, "column-widths-mini", "widths-mini", tableconfig.TableDensityMini)
}

func newColumnWidthsDensityPage(driver *gormdriver.GormDriver[City], slug, tableID string, density tableconfig.TableDensity) pages.IPanelPage {
	return pages.NewPanelTablePage[City](slug, slug, getCityColumnWidthsTable(driver, tableID, density)).
		Title("Column widths").
		Description("Resizable columns in a table with room to spare").
		NavHidden().
		ContentSize(enum.PageSizeFull)
}

func getCityColumnWidthsTable(driver *gormdriver.GormDriver[City], tableID string, density tableconfig.TableDensity) *table.TableDefinition[City] {
	return table.New[City](driver).
		ID(tableID).
		Density(density).
		PerPage(5, 10).
		Columns(
			columns.NewText[City]("Name").Sortable().Resizable(),
			columns.NewText[City]("Region").Sortable().Resizable(),
			columns.NewText[City]("Population").Numeric().Sortable().Resizable(),
		).
		RowActions(
			tableactions.NewRowAction[City]("open").
				Label("Open").
				Callback(func(ctx *ctxtable.TableRowAction[City]) error { return nil }),
		)
}
