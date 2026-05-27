package table

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	actions2 "github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/context/ctxTable"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/table/action"
	"github.com/iridiumgo/iridium/core/table/column"
	"github.com/iridiumgo/iridium/network/request"
)

func RegisterTableResolvers[T core.Model]() {
	bootstrap.RegisterContextResolver[*TableResolvable[T], *TableConcrete[T], *ctxDriver.Column](
		resolvers.TableResolver, func(ctx *ctxDriver.Column, rt *TableResolvable[T]) (*TableConcrete[T], error) {
			return &TableConcrete[T]{
				Slug:                     rt.RootSlug,
				ColumnsMap:               rt.ResolveColumns(ctx),
				HeaderActionsArr:         rt.ResolveHeaderActions(ctx),
				BulkActionsArr:           rt.ResolveBulkActions(ctx),
				ActionsArr:               rt.TableDefinition.ActionsArr,
				GroupedActions:           rt.TableDefinition.GroupedAction,
				SortArr:                  rt.TableDefinition.Sort,
				FiltersMap:               rt.TableDefinition.ResolveFilters(ctx),
				PaginationPerPageArr:     rt.TableDefinition.PaginationPerPageArr.Get(ctx),
				PaginateBool:             rt.TableDefinition.PaginateBool,
				PaginationStyleStr:       rt.TableDefinition.PaginationStyleStr.Get(ctx),
				InfiniteScrollBool:       rt.TableDefinition.InfiniteScrollBool.Get(ctx),
				ClickUrlStr:              rt.TableDefinition.ClickUrlStr,
				RowClickActionResolvable: rt.TableDefinition.RowClickActionResolvable,
				BulkActionPositionStr:    rt.TableDefinition.BulkActionPositionStr.Get(ctx),
				ActiveFilterPositionStr:  rt.TableDefinition.ActiveFilterPositionStr.Get(ctx),
				PollMsInt:                rt.TableDefinition.PollMsInt.Get(ctx),
				SearchDebounceMsInt:      rt.TableDefinition.SearchDebounceMsInt.Get(ctx),
			}, nil
		},
	)

	bootstrap.RegisterContextFactory[*TableResolvable[T], *ctxDriver.Column](
		resolvers.TableResolverList,
		func(w http.ResponseWriter, r *http.Request, _ *TableResolvable[T]) (*ctxDriver.Column, error) {
			tableRequest := request.NewTableRequest(r)
			return ctxDriver.NewColumnContext(r, w, tableRequest), nil
		},
	)

	// Resolve TableResolvable[T] -> TableInstance using the column context
	bootstrap.RegisterContextResolver[*TableResolvable[T], *TableInstance[T], *ctxDriver.Column](
		resolvers.TableResolverList,
		func(ctx *ctxDriver.Column, v *TableResolvable[T]) (*TableInstance[T], error) {
			// Resolve the driver
			d := v.TableDefinition.ModelDriver.Get(&ctxDriver.Resolve{
				Context: ctx.Context,
			})

			panelPath := ctx.GetPanelPath()
			concreteTable := *v.Resolve(ctx)
			if d == nil {
				logger.Assert("ModelDriver not set for table. Aborting render...")
				return &TableInstance[T]{}, nil
			}

			// Re-parse the request scoped to THIS table's FE id. On the initial
			// page load the browser URL carries each table's filters/search/sort
			// under a per-table namespace ("{feId}_search", "{feId}_filter[..]"),
			// so the un-namespaced ctx.TableRequest built by the context factory
			// misses them. NewTableRequestForTable reads the namespaced keys (and
			// falls back to un-namespaced for the data route), so the first render
			// applies the same state the client hydrates from the URL.
			ctx.TableRequest = request.NewTableRequestForTable(ctx.Request, v.TableDefinition.FEIdable.GetFEId())

			var driverFilters = make([]driver.IDriverFilter[T], 0)
			for _, filter := range concreteTable.FiltersMap.Values() {
				driverFilters = append(driverFilters, filter.GetDriverFilter())
			}

			data, err := d.ListQuery(concreteTable.DriverColumns(), driverFilters, ctx)
			if err != nil {
				return &TableInstance[T]{}, err
			}

			// Take the result data and instantiate columns for rendering
			var rowInstances = make([]TableRowInstance[T], 0)
			for index, rowResult := range data.Rows {
				var columnInstances = make([]column.IColumnInstance[T], 0)
				var concreteActions = make([]actions2.IActionConcrete, 0)

				// Resolve Columns
				for i, cellData := range rowResult.Data {
					tableCellContext := &ctxDriver.TableCell[T]{
						Column: ctx,
						Value:  cellData,
						Model:  &rowResult.Model,
					}
					columnInstances = append(
						columnInstances,
						concreteTable.GetColumnList()[i].Resolve(tableCellContext),
					)
				}

				tableRowActionContext := &ctxTable.TableRowAction[T]{
					Context:  context.NewContext(ctx.Request, ctx.Writer),
					Model:    &rowResult.Model,
					RowIndex: index,
				}
				for _, a := range concreteTable.ActionsArr {
					resolved := a.Copy().Resolve(tableRowActionContext)
					concreteActions = append(concreteActions, resolved)
				}

				// get Row Specific Values
				rowContext := &ctxDriver.TableRow[T]{
					Column: *ctx,
					Model:  &rowResult.Model,
				}

				var concreteGroupedActions *action.RowGroupedActionsConcrete
				// TODO implement copy for actions
				if concreteTable.GroupedActions != nil {
					concreteGroupedActions = concreteTable.GroupedActions.Resolve(tableRowActionContext)
				}

				// Resolve the optional row-click action down to its
				// concrete attributes — these (hx-post / hx-confirm /
				// data-modal-url / etc.) are spread onto the <tr> by
				// the row template so the row click drives the same
				// machinery as a regular action button.
				var rowClickAttrs templ.Attributes
				if concreteTable.RowClickActionResolvable != nil {
					resolved := concreteTable.RowClickActionResolvable.Copy().Resolve(tableRowActionContext)
					if resolved != nil {
						rowClickAttrs = resolved.GetButtonBlock().AttributesMap
					}
				}

				// Create row instance
				tr := TableRowInstance[T]{
					ID:                      rowResult.ID,
					Columns:                 columnInstances,
					Actions:                 concreteActions,
					GroupedActions:          concreteGroupedActions,
					IsSelectable:            concreteTable.HasABulkAction(),
					ClickUrl:                concreteTable.ClickUrlStr.Get(rowContext),
					RowClickAttributes:      rowClickAttrs,
					IsInfiniteTrigger:       concreteTable.InfiniteScrollBool == true && rowResult.ID == data.Rows[len(data.Rows)-1].ID,
					InfiniteTriggerUrl:      panelPath + concreteTable.Slug + "/table/row",
					InfiniteTriggerNextPage: int(data.Page + 1),
				}
				rowInstances = append(rowInstances, tr)
			}

			return &TableInstance[T]{
				Title:                   v.TableDefinition.TitleStr.Get(ctx),
				TitleIcon:               v.TableDefinition.TitleIconObj.Get(ctx),
				TitleDescription:        v.TableDefinition.TitleDescriptionStr.Get(ctx),
				FEIdable:                v.TableDefinition.FEIdable,
				BaseSlug:                v.RootSlug,
				Columns:                 concreteTable.ColumnsMap.Values(),
				HeaderActions:           concreteTable.HeaderActionsArr,
				BulkActions:             concreteTable.BulkActionsArr,
				Filters:                 concreteTable.FiltersMap.Values(),
				IsInfinitelyScrolling:   concreteTable.InfiniteScrollBool,
				TableRowInstances:       rowInstances,
				TableFooter:             *NewTableFooterConcrete[T](&ctx.TableRequest, data, concreteTable.PaginationPerPageArr, concreteTable.PaginationStyleStr),
				Searchable:              concreteTable.HasOneSearchableField(),
				BulkActionPositionStr:   concreteTable.BulkActionPositionStr,
				ActiveFilterPositionStr: concreteTable.ActiveFilterPositionStr,
				PollMs:                  concreteTable.PollMsInt,
				TableContentUrl:         panelPath + concreteTable.Slug + "/table/data",
				SearchDebounceMs:        concreteTable.SearchDebounceMsInt,
				EmptyMessage:            v.TableDefinition.EmptyMessageStr.Get(ctx),
			}, nil
		},
	)
}

// func (rt *TableResolvable[M]) resolveBulkActions(c *driver.Column) *collections.OrderedMap[string, actions.IActionConcrete] {
// 	var actions = collections.NewOrderedMap[string, actions.IActionConcrete]()
// 	for _, a := range rt.BulkActionsArr {
// 		resolvedAction := bootstrap.ResolveConcreteWithRequest()
// 		actions.Set(a.GetName(), a.Resolve(c.Writer, c.Request))
// 	}
// 	return actions
// }

func (rt *TableResolvable[M]) resolveActions(c *ctxDriver.Column) *collections.OrderedMap[string, actions2.IActionConcrete] {
	var actions = collections.NewOrderedMap[string, actions2.IActionConcrete]()
	for _, a := range rt.TableDefinition.ActionsArr {
		actions.Set(a.GetName(), a.ResolveRaw(c.Writer, c.Request))
	}
	return actions
}

func (rt *TableResolvable[T]) ResolveColumns(ctx *ctxDriver.Column) *collections.OrderedMap[string, column.IColumnConcrete[T]] {
	var columns = collections.NewOrderedMap[string, column.IColumnConcrete[T]]()
	for _, pair := range rt.TableDefinition.ColumnsMap.Items() {
		if pair.Value.ShouldHide(ctx) {
			continue
		}
		columns.Set(pair.Key, pair.Value.Resolve(ctx))
	}
	return columns
}

func (rt *TableResolvable[T]) ResolveBulkActions(ctx *ctxDriver.Column) []actions2.IActionConcrete {
	var actions = make([]actions2.IActionConcrete, 0)
	bulkActionCtx := &ctxTable.Table[T]{
		Context:      ctx.Context,
		TableRequest: ctx.TableRequest,
	}
	for _, a := range rt.TableDefinition.BulkActionsArr {
		actions = append(actions, a.Resolve(bulkActionCtx))
	}
	return actions
}

func (rt *TableResolvable[T]) ResolveHeaderActions(ctx *ctxDriver.Column) []actions2.IActionConcrete {
	var actions = make([]actions2.IActionConcrete, 0)
	headerActionCtx := &ctxTable.Table[T]{
		Context:      ctx.Context,
		TableRequest: ctx.TableRequest,
	}
	for _, a := range rt.TableDefinition.HeaderActionsArr {
		actions = append(actions, a.Resolve(headerActionCtx))
	}
	return actions
}
