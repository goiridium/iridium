package components

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
)

func RegisterCustomColumnResolvers[T core.Model, SearchQuery any, SortQuery any]() {
	registerTableColumnResolverOnce[*CustomColumnResolvable[T, SearchQuery, SortQuery]](func() {
		registerCustomColumnResolvers[T, SearchQuery, SortQuery]()
	})
}

func registerCustomColumnResolvers[T core.Model, SearchQuery any, SortQuery any]() {
	// Resolvable -> Concrete
	bootstrap.RegisterContextResolver[*CustomColumnResolvable[T, SearchQuery, SortQuery], *CustomColumnConcrete[T], *ctxDriver.Column](
		resolvers.CustomColumnResolver,
		func(ctx *ctxDriver.Column, v *CustomColumnResolvable[T, SearchQuery, SortQuery]) (*CustomColumnConcrete[T], error) {
			return &CustomColumnConcrete[T]{
				ColumnConcrete:             *v.ColumnResolvable.Resolve(ctx),
				CustomColumnCellResolvable: v.CustomColumnCellResolvable,
			}, nil
		},
	)
	// Concrete -> Instance - For cell level resolution
	bootstrap.RegisterContextResolver[*CustomColumnConcrete[T], *CustomColumnInstance[T], *ctxDriver.TableCell[T]](
		resolvers.CustomColumnResolver,
		func(ctx *ctxDriver.TableCell[T], v *CustomColumnConcrete[T]) (*CustomColumnInstance[T], error) {
			return &CustomColumnInstance[T]{
				ColumnInstance:           *v.ColumnConcrete.Resolve(ctx),
				CustomColumnCellConcrete: *v.CustomColumnCellResolvable.Resolve(ctx),
			}, nil
		},
	)

	// Cell Resolvers
	bootstrap.RegisterContextResolver[*CustomColumnCellResolvable[T], *CustomColumnCellConcrete, *ctxDriver.TableCell[T]](
		resolvers.CustomColumnResolver,
		func(ctx *ctxDriver.TableCell[T], v *CustomColumnCellResolvable[T]) (*CustomColumnCellConcrete, error) {
			return &CustomColumnCellConcrete{
				TemplComponent: v.TemplComponent.Get(ctx),
			}, nil
		},
	)
}
