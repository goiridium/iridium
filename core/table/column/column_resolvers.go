package column

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/logger"
)

func RegisterColumnResolvers[T any]() {
	// Resolvable -> Concrete
	bootstrap.RegisterContextResolver[*ColumnResolvable[T], *ColumConcrete[T], *context.ColumnContext](
		resolvers.BaseColumnResolver,
		func(ctx *context.ColumnContext, rc *ColumnResolvable[T]) (*ColumConcrete[T], error) {
			return &ColumConcrete[T]{
				ColumnCellResolvable: rc.ColumnCellResolvable,
				Key:                  rc.Key,
				LabelStr:             rc.LabelStr.Get(ctx),
				SortableBool:         rc.SortableBool.Get(ctx),
				SearchableBool:       rc.SearchableBool.Get(ctx),
				WidthStr:             "w-4",
				GormSortQueryFn:      rc.GormSortQueryFn,
				GormSearchQueryFn:    rc.GormSearchQueryFn,
				ApiSortQueryFn:       rc.ApiSortQueryFn,
				ApiSearchQueryFn:     rc.ApiSearchQueryFn,
				ArraySearchQueryFn:   rc.ArraySearchQueryFn,
				ArraySortQueryFn:     rc.ArraySortQueryFn,
			}, nil
		},
	)

	// Concrete -> Instance - Used when resolving individual cells. See embedded cell struct
	bootstrap.RegisterContextResolver[*ColumConcrete[T], *ColumnInstance[T], *context.TableCellContext[T]](
		resolvers.BaseColumnResolver,
		func(ctx *context.TableCellContext[T], v *ColumConcrete[T]) (*ColumnInstance[T], error) {
			cellValue := ctx.Value
			logger.Debug("IN here!!!")
			if v.StateCallbackFn != nil {
				logger.Debug("IN asdasdas!!!")
				cellValue = v.StateCallbackFn(cellValue, ctx)
			}
			return &ColumnInstance[T]{
				ColumConcrete:      *v,
				ColumnCellConcrete: *v.ColumnCellResolvable.Resolve(ctx),
				ValueStr:           cellValue,
			}, nil
		},
	)
}
