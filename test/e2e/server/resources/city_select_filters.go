package resources

import (
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/table/column/columns"
	"github.com/goiridium/iridium/core/table/filters"
)

// newSelectFiltersPage has a search and a searchable select filter above the
// table, for the specs that read the requests a filter change sends.
func newSelectFiltersPage(driver *gormdriver.GormDriver[City]) pages.IPanelPage {
	return pages.NewPanelTablePage[City]("select-filters", "select-filters", table.New[City](driver).
		Columns(
			columns.NewText[City]("Name").Searchable(),
			columns.NewText[City]("Region"),
		).
		Filters(
			filters.NewSelect[City]("Region").Options([]collections.Pair[string, string]{
				{Key: "Edmonton", Value: "Edmonton"},
				{Key: "Kamloops", Value: "Kamloops"},
				{Key: "Red Deer", Value: "Red Deer"},
			}).Searchable().AboveTable(),
		).
		PerPage(5)).
		Title("Select filters").
		NavHidden()
}
