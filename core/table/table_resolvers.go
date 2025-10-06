package table

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context"
)

func RegisterTableResolvers[T any]() {

	bootstrap.RegisterContextResolver[*TableResolvable[T], *TableConcrete, *context.ColumnContext](
		resolvers.TableResolver, func(ctx *context.ColumnContext, rt *TableResolvable[T]) (*TableConcrete, error) {
			return &TableConcrete{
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
}
