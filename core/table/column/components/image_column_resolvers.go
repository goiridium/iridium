package components

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
)

func RegisterImageColumnResolvers[T core.Model, SearchQuery any, SortQuery any]() {
	registerTableColumnResolverOnce[*ImageColumnResolvable[T, SearchQuery, SortQuery]](func() {
		registerImageColumnResolvers[T, SearchQuery, SortQuery]()
	})
}

func registerImageColumnResolvers[T core.Model, SearchQuery any, SortQuery any]() {

	// Resolvable -> Concrete
	bootstrap.RegisterContextResolver[*ImageColumnResolvable[T, SearchQuery, SortQuery], *ImageColumnConcrete[T], *ctxDriver.Column](
		resolvers.ImageColumnResolver,
		func(ctx *ctxDriver.Column, v *ImageColumnResolvable[T, SearchQuery, SortQuery]) (*ImageColumnConcrete[T], error) {
			return &ImageColumnConcrete[T]{
				ColumnConcrete:            *v.ColumnResolvable.Resolve(ctx),
				ImageColumnCellResolvable: v.ImageColumnCellResolvable,
			}, nil
		},
	)

	// Concrete -> Instance - Used for cell level resolution
	bootstrap.RegisterContextResolver[*ImageColumnConcrete[T], *ImageColumnInstance[T], *ctxDriver.TableCell[T]](
		resolvers.ImageColumnResolver,
		func(ctx *ctxDriver.TableCell[T], v *ImageColumnConcrete[T]) (*ImageColumnInstance[T], error) {
			return &ImageColumnInstance[T]{
				ColumnInstance:          *v.ColumnConcrete.Resolve(ctx),
				ImageColumnCellConcrete: *v.ImageColumnCellResolvable.Resolve(ctx),
			}, nil
		},
	)

	// Cell Resolvers
	bootstrap.RegisterContextResolver[*ImageColumnCellResolvable[T], *ImageColumnCellConcrete, *ctxDriver.TableCell[T]](
		resolvers.ImageColumnResolver,
		func(ctx *ctxDriver.TableCell[T], v *ImageColumnCellResolvable[T]) (*ImageColumnCellConcrete, error) {
			return &ImageColumnCellConcrete{
				PathStr:     v.PathStr.Get(ctx),
				AltPathStr:  v.AltPathStr.Get(ctx),
				RoundedBool: v.RoundedBool.Get(ctx),
			}, nil
		},
	)
}
