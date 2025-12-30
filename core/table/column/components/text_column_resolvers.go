package components

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
)

func RegisterTextColumnResolvers[T core.Model, SearchQuery any, SortQuery any]() {
	// Resolvable -> Concrete
	bootstrap.RegisterContextResolver[*TextColumnResolvable[T, SearchQuery, SortQuery], *TextColumnConcrete[T], *ctxDriver.ColumnContext](
		resolvers.TextColumnResolver,
		func(ctx *ctxDriver.ColumnContext, v *TextColumnResolvable[T, SearchQuery, SortQuery]) (*TextColumnConcrete[T], error) {
			return &TextColumnConcrete[T]{
				ColumConcrete:            *v.ColumnResolvable.Resolve(ctx),
				TextColumnCellResolvable: v.TextColumnCellResolvable,
			}, nil
		},
	)

	// Concrete -> Instance - Used when resolving individual cells. See embedded cell struct
	bootstrap.RegisterContextResolver[*TextColumnConcrete[T], *TextColumnInstance[T], *ctxDriver.TableCellContext[T]](
		resolvers.TextColumnResolver,
		func(ctx *ctxDriver.TableCellContext[T], v *TextColumnConcrete[T]) (*TextColumnInstance[T], error) {
			return &TextColumnInstance[T]{
				ColumnInstance:         *v.ColumConcrete.Resolve(ctx),
				TextColumnCellConcrete: *v.TextColumnCellResolvable.Resolve(ctx),
			}, nil
		},
	)

	// Cell Resolvers
	bootstrap.RegisterContextResolver[*TextColumnCellResolvable[T], *TextColumnCellConcrete, *ctxDriver.TableCellContext[T]](
		resolvers.TextColumnResolver,
		func(ctx *ctxDriver.TableCellContext[T], v *TextColumnCellResolvable[T]) (*TextColumnCellConcrete, error) {
			return &TextColumnCellConcrete{}, nil
		},
	)
}
