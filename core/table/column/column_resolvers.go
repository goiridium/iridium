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
				Key:            rc.Key,
				LabelStr:       rc.LabelStr.Get(ctx),
				SortableBool:   rc.SortableBool.Get(ctx),
				SortQueryFn:    rc.SortQueryFn,
				SearchableBool: rc.SearchableBool.Get(ctx),
				SearchQueryFn:  rc.SearchQueryFn,
				WidthStr:       "w-4",
			}, nil
		},
	)
}
