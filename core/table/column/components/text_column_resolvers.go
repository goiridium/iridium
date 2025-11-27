package components

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
)

func RegisterTextColumnResolvers[T core.Model]() {
	// Resolvable -> Concrete
	bootstrap.RegisterContextResolver[*TextColumnResolvable[T, any, any], *TextColumnConcrete[T], *context.ColumnContext](
		resolvers.TextColumnResolver,
		func(ctx *context.ColumnContext, v *TextColumnResolvable[T, any, any]) (*TextColumnConcrete[T], error) {
			return &TextColumnConcrete[T]{
				ColumConcrete:            *v.ColumnResolvable.Resolve(ctx),
				TextColumnCellResolvable: v.TextColumnCellResolvable,
			}, nil
		},
	)

	// Concrete -> Instance - Used when resolving individual cells. See embedded cell struct
	bootstrap.RegisterContextResolver[*TextColumnConcrete[T], *TextColumnInstance[T], *context.TableCellContext[T]](
		resolvers.TextColumnResolver,
		func(ctx *context.TableCellContext[T], v *TextColumnConcrete[T]) (*TextColumnInstance[T], error) {
			return &TextColumnInstance[T]{
				ColumnInstance:         *v.ColumConcrete.Resolve(ctx),
				TextColumnCellConcrete: *v.TextColumnCellResolvable.Resolve(ctx),
			}, nil
		},
	)

	// Cell Resolvers
	bootstrap.RegisterContextResolver[*TextColumnCellResolvable[T], *TextColumnCellConcrete, *context.TableCellContext[T]](
		resolvers.TextColumnResolver,
		func(ctx *context.TableCellContext[T], v *TextColumnCellResolvable[T]) (*TextColumnCellConcrete, error) {
			return &TextColumnCellConcrete{}, nil
		},
	)
}
