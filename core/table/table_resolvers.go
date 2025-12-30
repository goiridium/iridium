package table

import (
	"net/http"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/table/action"
	"github.com/iridiumgo/iridium/core/table/column"
	"github.com/iridiumgo/iridium/network/request"
)

func RegisterTableResolvers[T core.Model]() {
	bootstrap.RegisterContextResolver[*TableResolvable[T], *TableConcrete[T], *ctxDriver.ColumnContext](
		resolvers.TableResolver, func(ctx *ctxDriver.ColumnContext, rt *TableResolvable[T]) (*TableConcrete[T], error) {
			return &TableConcrete[T]{
				Slug:                    rt.RootSlug,
				ColumnsMap:              rt.ResolveColumns(ctx),
				HeaderActionsArr:        rt.ResolveHeaderActions(ctx),
				BulkActionsArr:          rt.ResolveBulkActions(ctx),
				ActionsArr:              rt.TableDefinition.ActionsArr,
				GroupedActions:          rt.TableDefinition.GroupedAction,
				SortArr:                 rt.TableDefinition.Sort,
				FiltersMap:              rt.TableDefinition.FiltersMap,
				PaginationPerPageArr:    rt.TableDefinition.PaginationPerPageArr.Get(ctx),
				PaginateBool:            rt.TableDefinition.PaginateBool,
				PaginationStyleStr:      rt.TableDefinition.PaginationStyleStr.Get(ctx),
				InfiniteScrollBool:      rt.TableDefinition.InfiniteScrollBool.Get(ctx),
				ClickUrlStr:             rt.TableDefinition.ClickUrlStr,
				BulkActionPositionStr:   rt.TableDefinition.BulkActionPositionStr.Get(ctx),
				ActiveFilterPositionStr: rt.TableDefinition.ActiveFilterPositionStr.Get(ctx),
				PollMsInt:               rt.TableDefinition.PollMsInt.Get(ctx),
				SearchDebounceMsInt:     rt.TableDefinition.SearchDebounceMsInt.Get(ctx),
			}, nil
		},
	)

	bootstrap.RegisterContextFactory[*TableResolvable[T], *ctxDriver.ColumnContext](
		resolvers.TableResolverList,
		func(w http.ResponseWriter, r *http.Request, _ *TableResolvable[T]) (*ctxDriver.ColumnContext, error) {
			tableRequest := request.NewTableRequest(r)
			return ctxDriver.NewColumnContext(r, w, tableRequest), nil
		},
	)

	// Resolve TableResolvable[T] -> TableInstance using the column context
	bootstrap.RegisterContextResolver[*TableResolvable[T], *TableInstance[T], *ctxDriver.ColumnContext](
		resolvers.TableResolverList,
		func(ctx *ctxDriver.ColumnContext, v *TableResolvable[T]) (*TableInstance[T], error) {
			panelPath := ctx.GetPanelPath()
			concreteTable := *v.Resolve(ctx)
			if v.TableDefinition.ModelDriver == nil {
				logger.Assert("ModelDriver not set for table. Aborting render...")
				return &TableInstance[T]{}, nil
			}

			var driverFilters = make([]driver.IDriverFilter[T], 0)
			for _, filter := range concreteTable.FiltersMap.Values() {
				driverFilters = append(driverFilters, filter.GetDriverFilter())
			}

			data, err := v.TableDefinition.ModelDriver.ListQuery(concreteTable.DriverColumns(), driverFilters, ctx)
			if err != nil {
				return &TableInstance[T]{}, err
			}

			// Take the result data and instantiate columns for rendering
			var rowInstances = make([]TableRowInstance[T], 0)
			for index, rowResult := range data.Rows {
				var columnInstances []column.IColumnInstance[T]
				var concreteActions []*action.RowActionConcrete[T]

				// Resolve Columns
				for i, cellData := range rowResult.Data {
					tableCellContext := &ctxDriver.TableCellContext[T]{
						ColumnContext: ctx,
						Value:         cellData,
						Model:         &rowResult.Model,
					}
					columnInstances = append(
						columnInstances,
						concreteTable.GetColumnList()[i].Resolve(tableCellContext),
					)
				}

				tableRowActionContext := &context.TableRowActionContext[T]{
					Context:  context.NewContext(ctx.Request, ctx.Writer),
					Model:    &rowResult.Model,
					RowIndex: index,
				}
				// Resolve Actions - Need to provide the row ID to resolve each action's instance.
				for _, action := range concreteTable.ActionsArr {
					concreteActions = append(concreteActions, action.Resolve(tableRowActionContext))
				}

				// Get Row Specific Values
				rowContext := &ctxDriver.TableRowContext[T]{
					ColumnContext: *ctx,
					Model:         &rowResult.Model,
				}

				var concreteGroupedActions *action.RowGroupedActionsConcrete
				if concreteTable.GroupedActions != nil {
					concreteGroupedActions = concreteTable.GroupedActions.Resolve(tableRowActionContext)
				}

				// Create row instance
				tr := TableRowInstance[T]{
					ID:                      rowResult.ID,
					Columns:                 columnInstances,
					Actions:                 concreteActions,
					GroupedActions:          concreteGroupedActions,
					IsSelectable:            concreteTable.HasABulkAction(),
					ClickUrl:                concreteTable.ClickUrlStr.Get(rowContext),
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
			}, nil
		},
	)
}

// func (rt *TableResolvable[M]) resolveBulkActions(c *driver.ColumnContext) *collections.OrderedMap[string, actions.IActionConcrete] {
// 	var actions = collections.NewOrderedMap[string, actions.IActionConcrete]()
// 	for _, a := range rt.BulkActionsArr {
// 		resolvedAction := bootstrap.ResolveConcreteWithRequest()
// 		actions.Set(a.GetName(), a.Resolve(c.Writer, c.Request))
// 	}
// 	return actions
// }

func (rt *TableResolvable[M]) resolveActions(c *ctxDriver.ColumnContext) *collections.OrderedMap[string, *action.RowActionConcrete[M]] {
	var actions = collections.NewOrderedMap[string, *action.RowActionConcrete[M]]()
	for _, a := range rt.TableDefinition.ActionsArr {
		actions.Set(a.GetName(), a.ResolveRaw(c.Writer, c.Request))
	}
	return actions
}

func (rt *TableResolvable[T]) ResolveColumns(ctx *ctxDriver.ColumnContext) *collections.OrderedMap[string, column.IColumnConcrete[T]] {
	var columns = collections.NewOrderedMap[string, column.IColumnConcrete[T]]()
	for _, pair := range rt.TableDefinition.ColumnsMap.Items() {
		if pair.Value.IsHidden() {
			continue
		}
		columns.Set(pair.Key, pair.Value.Resolve(ctx))
	}
	return columns
}

func (rt *TableResolvable[T]) ResolveBulkActions(ctx *ctxDriver.ColumnContext) []*action.BulkActionConcrete[T] {
	var actions = make([]*action.BulkActionConcrete[T], 0)
	bulkActionCtx := &context.TableContext[T]{
		Context:      ctx.Context,
		TableRequest: ctx.TableRequest,
	}
	for _, a := range rt.TableDefinition.BulkActionsArr {
		actions = append(actions, a.Resolve(bulkActionCtx))
	}
	return actions
}

func (rt *TableResolvable[T]) ResolveHeaderActions(ctx *ctxDriver.ColumnContext) []*action.HeaderActionConcrete[T] {
	var actions = make([]*action.HeaderActionConcrete[T], 0)
	headerActionCtx := &context.TableContext[T]{
		Context:      ctx.Context,
		TableRequest: ctx.TableRequest,
	}
	for _, a := range rt.TableDefinition.HeaderActionsArr {
		actions = append(actions, a.Resolve(headerActionCtx))
	}
	return actions
}
