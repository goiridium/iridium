package resources

import (
	"strconv"
	"strings"

	"github.com/goiridium/iridium/core/action/actions"
	"github.com/goiridium/iridium/core/context/ctxtable"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/table/column/columns"
	"github.com/goiridium/iridium/core/table/filters"
	"github.com/goiridium/iridium/core/table/tableactions"
)

// newInfiniteActionsPage is a live infinite-scroll table whose rows can be
// selected and have their own actions and an actions menu, for the specs
// that check every row's components. It is left out of the sidebar.
func newInfiniteActionsPage(driver *gormdriver.GormDriver[City]) pages.IPanelPage {
	return pages.NewPanelTablePage[City]("infinite-actions", "infinite-actions", getCityActionsTable(driver).InfiniteScroll().Live()).
		Title("Cities with actions (infinite)").
		Description("Selectable rows with actions, loaded as you scroll").
		NavHidden()
}

// newPagedActionsPage is the same live table with pages.
func newPagedActionsPage(driver *gormdriver.GormDriver[City]) pages.IPanelPage {
	return pages.NewPanelTablePage[City]("paged-actions", "paged-actions", getCityActionsTable(driver).Live()).
		Title("Cities with actions (paged)").
		Description("Selectable rows with actions, a page at a time").
		NavHidden()
}

// newClickToSelectPage is a table whose rows a click selects, without actions
// for them, a title or a top bar, for the specs of what opens above its rows.
func newClickToSelectPage(driver *gormdriver.GormDriver[City]) pages.IPanelPage {
	return pages.NewPanelTablePage[City]("click-to-select", "click-to-select", table.New[City](driver).
		ClickToSelect().
		Columns(
			columns.NewText[City]("Name").Sortable(),
			columns.NewText[City]("Population").Numeric(),
		)).
		Title("Cities a click selects").
		Description("No title, top bar or bulk actions").
		NavHidden()
}

func getCityActionsTable(driver *gormdriver.GormDriver[City]) *table.TableDefinition[City] {
	return table.New[City](driver).
		Columns(
			columns.NewText[City]("Name").Sortable(),
			columns.NewText[City]("Population").Sortable().Numeric(),
		).
		Filters(
			filters.NewText[City]("Region").Label("City region").AboveTable(),
		).
		BulkActions(
			tableactions.NewBulkAction[City]("verify-selected").
				Label("Verify selected").
				Callback(func(ctx *ctxtable.TableBulkAction[City]) error {
					ctx.GetWriter().Header().Set("X-Iridium-E2E-Selected-Count", strconv.Itoa(len(ctx.Models)))
					ids := make([]string, len(ctx.Models))
					for i, city := range ctx.Models {
						ids[i] = strconv.Itoa(int(city.ID))
					}
					ctx.GetWriter().Header().Set("X-Iridium-E2E-Selected-IDs", strings.Join(ids, ","))
					return nil
				}),
			tableactions.NewBulkAction[City]("delete-selected").
				Label("Delete selected").
				Callback(func(ctx *ctxtable.TableBulkAction[City]) error {
					rows := make([]*City, len(ctx.Models))
					for i := range ctx.Models {
						rows[i] = &ctx.Models[i]
					}
					if err := driver.Delete(ctx.Request.Context(), rows...); err != nil {
						return err
					}
					ctx.GetWriter().Header().Set("X-Iridium-E2E-Deleted-Count", strconv.Itoa(len(rows)))
					ctx.Trigger("refresh-table", nil)
					return nil
				}),
		).
		RowActions(
			tableactions.NewRowAction[City]("inspect").
				Label("Inspect").
				Tooltip("Inspect this city").
				Callback(func(ctx *ctxtable.TableRowAction[City]) error {
					ctx.GetWriter().Header().Set("X-Iridium-E2E-Inspected", strconv.Itoa(int(ctx.Model.ID)))
					return nil
				}),
		).
		GroupedActions(tableactions.NewRowGroupedActions[City]().MenuActions(
			actions.NewMenuAction[*ctxtable.TableRowAction[City], City]("pin").
				Label("Pin").
				Callback(func(ctx *ctxtable.TableRowAction[City]) error {
					ctx.GetWriter().Header().Set("X-Iridium-E2E-Pinned", strconv.Itoa(int(ctx.Model.ID)))
					return nil
				}),
		))
}
