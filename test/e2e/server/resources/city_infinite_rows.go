package resources

import (
	"strconv"

	"github.com/goiridium/iridium/core/context/ctxtable"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/table/column/columns"
	"github.com/goiridium/iridium/core/table/filters"
	"github.com/goiridium/iridium/core/table/tableactions"
)

// newInfiniteRowsPage is an infinite-scroll table whose rows differ in height,
// for the specs that check its height and its resize handle: only the cities
// under a million people have a button, which makes their rows taller, and the
// first city isn't one of them. ?filter[Region]=Edmonton leaves five rows, the
// last of them with a button. It is left out of the sidebar.
func newInfiniteRowsPage(driver *gormdriver.GormDriver[City]) pages.IPanelPage {
	return pages.NewPanelTablePage[City]("infinite-rows", "infinite-rows", getCityInfiniteRowsTable(driver, "infinite-rows")).
		Title("Cities (infinite, some with a button)").
		Description("Infinite scroll with rows of different heights").
		NavHidden()
}

// newInfiniteRowsBarPage is the same table with the bottom bar, which holds
// the resize handle beside the record count.
func newInfiniteRowsBarPage(driver *gormdriver.GormDriver[City]) pages.IPanelPage {
	return pages.NewPanelTablePage[City]("infinite-rows-bar", "infinite-rows-bar", getCityInfiniteRowsTable(driver, "infinite-rows-bar").InfiniteScrollingBottomBar()).
		Title("Cities (infinite, with a bottom bar)").
		Description("Infinite scroll with the record count below").
		NavHidden()
}

func getCityInfiniteRowsTable(driver *gormdriver.GormDriver[City], tableID string) *table.TableDefinition[City] {
	return table.New[City](driver).
		ID(tableID).
		PerPage(10, 1).
		InfiniteScroll().
		Persist().
		Columns(
			columns.NewText[City]("Name").Sortable(),
			columns.NewText[City]("Region"),
			columns.NewText[City]("Population").Sortable().Numeric(),
		).
		Filters(
			filters.NewSelect[City]("Region").Hidden(),
		).
		RowActions(
			tableactions.NewRowAction[City]("inspect").
				Label("Inspect").
				Outline().
				HiddenFn(func(ctx *ctxtable.TableRowAction[City]) (bool, error) {
					return ctx.Model.Population >= 1_000_000, nil
				}).
				Callback(func(ctx *ctxtable.TableRowAction[City]) error {
					ctx.GetWriter().Header().Set("X-Iridium-E2E-Inspected", strconv.Itoa(int(ctx.Model.ID)))
					return nil
				}),
		)
}
