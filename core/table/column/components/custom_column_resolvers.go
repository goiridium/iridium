package components

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
)

func RegisterCustomColumnResolvers[T core.Model, SearchQuery any, SortQuery any]() {
	// Resolvable -> Concrete
	bootstrap.RegisterContextResolver[*CustomColumnResolvable[T, SearchQuery, SortQuery], *CustomColumnConcrete[T], *context.ColumnContext](
		resolvers.CustomColumnResolver,
		func(ctx *context.ColumnContext, v *CustomColumnResolvable[T, SearchQuery, SortQuery]) (*CustomColumnConcrete[T], error) {
			return &CustomColumnConcrete[T]{
				ColumConcrete:              *v.ColumnResolvable.Resolve(ctx),
				CustomColumnCellResolvable: v.CustomColumnCellResolvable,
			}, nil
		},
	)
	// Concrete -> Instance - For cell level resolution
	bootstrap.RegisterContextResolver[*CustomColumnConcrete[T], *CustomColumnInstance[T], *context.TableCellContext[T]](
		resolvers.CustomColumnResolver,
		func(ctx *context.TableCellContext[T], v *CustomColumnConcrete[T]) (*CustomColumnInstance[T], error) {
			return &CustomColumnInstance[T]{
				ColumnInstance:           *v.ColumConcrete.Resolve(ctx),
				CustomColumnCellConcrete: *v.CustomColumnCellResolvable.Resolve(ctx),
			}, nil
		},
	)

	// Cell Resolvers
	bootstrap.RegisterContextResolver[*CustomColumnCellResolvable[T], *CustomColumnCellConcrete, *context.TableCellContext[T]](
		resolvers.CustomColumnResolver,
		func(ctx *context.TableCellContext[T], v *CustomColumnCellResolvable[T]) (*CustomColumnCellConcrete, error) {
			return &CustomColumnCellConcrete{
				TemplComponent: v.TemplComponent.Get(ctx),
			}, nil
		},
	)
}
