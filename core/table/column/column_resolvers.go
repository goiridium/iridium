package column

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
)

func RegisterColumnResolvers[T core.Model]() {
	// Resolvable -> Concrete
	bootstrap.RegisterContextResolver[*ColumnResolvable[T, any, any], *ColumConcrete[T, any, any], *context.ColumnContext](
		resolvers.BaseColumnResolver,
		func(ctx *context.ColumnContext, rc *ColumnResolvable[T, any, any]) (*ColumConcrete[T, any, any], error) {
			return &ColumConcrete[T, any, any]{
				ColumnCellResolvable: rc.ColumnCellResolvable,
				Key:                  rc.Key,
				LabelStr:             rc.LabelStr.Get(ctx),
				SortableBool:         rc.SortableBool.Get(ctx),
				SearchableBool:       rc.SearchableBool.Get(ctx),
				WidthStr:             "w-4",
			}, nil
		},
	)

	// Concrete -> Instance - Used when resolving individual cells. See embedded cell struct
	bootstrap.RegisterContextResolver[*ColumConcrete[T, any, any], *ColumnInstance[T, any, any], *context.TableCellContext[T]](
		resolvers.BaseColumnResolver,
		func(ctx *context.TableCellContext[T], v *ColumConcrete[T, any, any]) (*ColumnInstance[T, any, any], error) {
			cellValue := ctx.Value
			if v.StateCallbackFn != nil {
				cellValue = v.StateCallbackFn(cellValue, ctx)
			}
			return &ColumnInstance[T, any, any]{
				ColumConcrete:      *v,
				ColumnCellConcrete: *v.ColumnCellResolvable.Resolve(ctx),
				ValueStr:           cellValue,
			}, nil
		},
	)
}
