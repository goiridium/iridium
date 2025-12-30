package components

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
)

func RegisterIconColumnResolvers[T core.Model, SearchQuery any, SortQuery any]() {
	// Resolvable -> Concrete
	bootstrap.RegisterContextResolver[*IconColumnResolvable[T, SearchQuery, SortQuery], *IconColumnConcrete[T], *ctxDriver.ColumnContext](
		resolvers.IconColumnResolver,
		func(ctx *ctxDriver.ColumnContext, v *IconColumnResolvable[T, SearchQuery, SortQuery]) (*IconColumnConcrete[T], error) {
			return &IconColumnConcrete[T]{
				ColumConcrete:            *v.ColumnResolvable.Resolve(ctx),
				IconColumnCellResolvable: v.IconColumnCellResolvable,
			}, nil
		},
	)

	// Concrete -> Instance - for cell level resolution
	bootstrap.RegisterContextResolver[*IconColumnConcrete[T], *IconColumnInstance[T], *ctxDriver.TableCellContext[T]](
		resolvers.IconColumnResolver,
		func(ctx *ctxDriver.TableCellContext[T], v *IconColumnConcrete[T]) (*IconColumnInstance[T], error) {
			return &IconColumnInstance[T]{
				ColumnInstance:         *v.ColumConcrete.Resolve(ctx),
				IconColumnCellConcrete: *v.IconColumnCellResolvable.Resolve(ctx),
			}, nil
		},
	)

	// Cell Resolvers
	bootstrap.RegisterContextResolver[*IconColumnCellResolvable[T], *IconColumnCellConcrete, *ctxDriver.TableCellContext[T]](
		resolvers.IconColumnResolver,
		func(ctx *ctxDriver.TableCellContext[T], v *IconColumnCellResolvable[T]) (*IconColumnCellConcrete, error) {
			return &IconColumnCellConcrete{
				IconObj: v.IconObj.Get(ctx),
			}, nil
		},
	)
}
