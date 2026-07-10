package components

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
)

func RegisterTextColumnResolvers[T core.Model, SearchQuery any, SortQuery any]() {
	registerTableColumnResolverOnce[*TextColumnResolvable[T, SearchQuery, SortQuery]](func() {
		registerTextColumnResolvers[T, SearchQuery, SortQuery]()
	})
}

func registerTextColumnResolvers[T core.Model, SearchQuery any, SortQuery any]() {
	// Resolvable -> Concrete
	bootstrap.RegisterContextResolver[*TextColumnResolvable[T, SearchQuery, SortQuery], *TextColumnConcrete[T], *ctxDriver.Column](
		resolvers.TextColumnResolver,
		func(ctx *ctxDriver.Column, v *TextColumnResolvable[T, SearchQuery, SortQuery]) (*TextColumnConcrete[T], error) {
			return &TextColumnConcrete[T]{
				ColumnConcrete:           *v.ColumnResolvable.Resolve(ctx),
				TextColumnCellResolvable: v.TextColumnCellResolvable,
			}, nil
		},
	)

	// Concrete -> Instance - Used when resolving individual cells. See embedded cell struct
	bootstrap.RegisterContextResolver[*TextColumnConcrete[T], *TextColumnInstance[T], *ctxDriver.TableCell[T]](
		resolvers.TextColumnResolver,
		func(ctx *ctxDriver.TableCell[T], v *TextColumnConcrete[T]) (*TextColumnInstance[T], error) {
			return &TextColumnInstance[T]{
				ColumnInstance:         *v.ColumnConcrete.Resolve(ctx),
				TextColumnCellConcrete: *v.TextColumnCellResolvable.Resolve(ctx),
			}, nil
		},
	)

	// Cell Resolvers
	bootstrap.RegisterContextResolver[*TextColumnCellResolvable[T], *TextColumnCellConcrete, *ctxDriver.TableCell[T]](
		resolvers.TextColumnResolver,
		func(ctx *ctxDriver.TableCell[T], v *TextColumnCellResolvable[T]) (*TextColumnCellConcrete, error) {
			return &TextColumnCellConcrete{}, nil
		},
	)
}
