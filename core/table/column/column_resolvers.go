package column

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context"
)

func RegisterColumnResolvers[T any]() {
	bootstrap.RegisterContextResolver[*ColumnResolvable[T], *ColumConcrete, *context.ColumnContext](
		resolvers.BaseColumnResolver,
		func(ctx *context.ColumnContext, rc *ColumnResolvable[T]) (*ColumConcrete, error) {
			return &ColumConcrete{
				Key:               rc.Key,
				LabelStr:          rc.LabelStr.Get(ctx),
				SortableBool:      rc.SortableBool.Get(ctx),
				SearchableBool:    rc.SearchableBool.Get(ctx),
				WidthStr:          "w-4",
				GormSortQueryFn:   rc.GormSortQueryFn,
				GormSearchQueryFn: rc.GormSearchQueryFn,
				ApiSortQueryFn:    rc.ApiSortQueryFn,
				ApiSearchQueryFn:  rc.ApiSearchQueryFn,
				// TODO - fix types for array seach and sort
				ArraySearchQueryFn: rc.ArraySearchQueryFn,
				ArraySortQueryFn:   rc.ArraySortQueryFn,
			}, nil
		},
	)
}
