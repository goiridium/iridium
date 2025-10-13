package table

import (
	"net/http"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/table/action"
	"github.com/iridiumgo/iridium/core/table/column"
	"github.com/iridiumgo/iridium/network/request"
)

func RegisterTableResolvers[T any]() {

	bootstrap.RegisterContextResolver[*TableResolvable[T], *TableConcrete[T], *context.ColumnContext](
		resolvers.TableResolver, func(ctx *context.ColumnContext, rt *TableResolvable[T]) (*TableConcrete[T], error) {
			return &TableConcrete[T]{
				Slug:               rt.Slug,
				ColumnsMap:         rt.resolveColumns(ctx),
				BulkActionsArr:     rt.resolveBulkActions(ctx).Values(),
				ActionsArr:         rt.resolveActions(ctx).Values(),
				SortArr:            rt.Sort,
				FiltersMap:         rt.FiltersMap,
				PaginationOptions:  rt.PaginationOptions,
				PaginateBool:       rt.PaginateBool,
				InfiniteScrollBool: rt.InfiniteScrollBool.Get(ctx),
			}, nil
		},
	)

	bootstrap.RegisterContextFactory[TableResolvable[T], *context.ColumnContext](
		resolvers.TableResolverList,
		func(w http.ResponseWriter, r *http.Request, _ TableResolvable[T]) (*context.ColumnContext, error) {
			tableRequest := request.NewTableRequest(r)
			return context.NewColumnContext(r, w, tableRequest), nil
		},
	)

	// Resolve TableResolvable[T] -> TableInstance using the column context
	bootstrap.RegisterContextResolver[TableResolvable[T], TableInstance[T], *context.ColumnContext](
		resolvers.TableResolverList,
		func(ctx *context.ColumnContext, v TableResolvable[T]) (TableInstance[T], error) {
			concreteTable := *v.Resolve(ctx)
			if v.ModelDriver == nil {
				logger.Assert("ModelDriver not set for table. Aborting render...")
				return TableInstance[T]{}, nil
			}
			data, err := v.ModelDriver.ListQuery(concreteTable.DriverColumns(), v.FiltersMap.Values(), ctx)
			if err != nil {
				return TableInstance[T]{}, err
			}

			// Take the result data and instantiate columns for rendering
			var rowInstances = make([]TableRowInstance[T], 0)
			for index, rowResult := range data.Rows {
				var columnInstances []column.IColumnInstance[T]
				var actionInstances []action.RowActionInstance[T]

				// Resolve Columns
				tableCellContext := &context.TableCellContext[T]{
					ColumnContext: *ctx,
					Value:         rowResult.Data[index],
					Model:         &rowResult.Model,
				}
				columnInstances = append(
					columnInstances,
					concreteTable.GetColumnList()[index].Resolve(tableCellContext),
				)

				// Resolve Actions - TODO

				// Create row instance
				tr := TableRowInstance[T]{
					Columns: columnInstances,
					Actions: actionInstances,
				}
				rowInstances = append(rowInstances, tr)
			}

			return TableInstance[T]{
				Schema:       concreteTable,
				Options:      ctx.TableRequest,
				RowInstances: rowInstances,
			}, nil
		},
	)
}
