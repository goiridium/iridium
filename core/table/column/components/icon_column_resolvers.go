package components

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
)

func RegisterIconColumnResolvers[T core.Model, SearchQuery any, SortQuery any]() {
	registerTableColumnResolverOnce[*IconColumnResolvable[T, SearchQuery, SortQuery]](func() {
		registerIconColumnResolvers[T, SearchQuery, SortQuery]()
	})
}

func registerIconColumnResolvers[T core.Model, SearchQuery any, SortQuery any]() {
	// Resolvable -> Concrete
	bootstrap.RegisterContextResolver[*IconColumnResolvable[T, SearchQuery, SortQuery], *IconColumnConcrete[T], *ctxDriver.Column](
		resolvers.IconColumnResolver,
		func(ctx *ctxDriver.Column, v *IconColumnResolvable[T, SearchQuery, SortQuery]) (*IconColumnConcrete[T], error) {
			return &IconColumnConcrete[T]{
				ColumnConcrete:           *v.ColumnResolvable.Resolve(ctx),
				IconColumnCellResolvable: v.IconColumnCellResolvable,
			}, nil
		},
	)

	// Concrete -> Instance - for cell level resolution
	bootstrap.RegisterContextResolver[*IconColumnConcrete[T], *IconColumnInstance[T], *ctxDriver.TableCell[T]](
		resolvers.IconColumnResolver,
		func(ctx *ctxDriver.TableCell[T], v *IconColumnConcrete[T]) (*IconColumnInstance[T], error) {
			return &IconColumnInstance[T]{
				ColumnInstance:         *v.ColumnConcrete.Resolve(ctx),
				IconColumnCellConcrete: *v.IconColumnCellResolvable.Resolve(ctx),
			}, nil
		},
	)

	// Cell Resolvers
	bootstrap.RegisterContextResolver[*IconColumnCellResolvable[T], *IconColumnCellConcrete, *ctxDriver.TableCell[T]](
		resolvers.IconColumnResolver,
		func(ctx *ctxDriver.TableCell[T], v *IconColumnCellResolvable[T]) (*IconColumnCellConcrete, error) {
			return &IconColumnCellConcrete{
				IconObj: v.IconObj.Get(ctx),
			}, nil
		},
	)
}
