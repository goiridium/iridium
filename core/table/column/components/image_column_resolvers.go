package components

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
)

func RegisterImageColumnResolvers[T core.Model, SearchQuery any, SortQuery any]() {

	// Resolvable -> Concrete
	bootstrap.RegisterContextResolver[*ImageColumnResolvable[T, SearchQuery, SortQuery], *ImageColumnConcrete[T], *ctxDriver.ColumnContext](
		resolvers.ImageColumnResolver,
		func(ctx *ctxDriver.ColumnContext, v *ImageColumnResolvable[T, SearchQuery, SortQuery]) (*ImageColumnConcrete[T], error) {
			return &ImageColumnConcrete[T]{
				ColumConcrete:             *v.ColumnResolvable.Resolve(ctx),
				ImageColumnCellResolvable: v.ImageColumnCellResolvable,
			}, nil
		},
	)

	// Concrete -> Instance - Used for cell level resolution
	bootstrap.RegisterContextResolver[*ImageColumnConcrete[T], *ImageColumnInstance[T], *ctxDriver.TableCellContext[T]](
		resolvers.ImageColumnResolver,
		func(ctx *ctxDriver.TableCellContext[T], v *ImageColumnConcrete[T]) (*ImageColumnInstance[T], error) {
			return &ImageColumnInstance[T]{
				ColumnInstance:          *v.ColumConcrete.Resolve(ctx),
				ImageColumnCellConcrete: *v.ImageColumnCellResolvable.Resolve(ctx),
			}, nil
		},
	)

	// Cell Resolvers
	bootstrap.RegisterContextResolver[*ImageColumnCellResolvable[T], *ImageColumnCellConcrete, *ctxDriver.TableCellContext[T]](
		resolvers.ImageColumnResolver,
		func(ctx *ctxDriver.TableCellContext[T], v *ImageColumnCellResolvable[T]) (*ImageColumnCellConcrete, error) {
			return &ImageColumnCellConcrete{
				PathStr:     v.PathStr.Get(ctx),
				AltPathStr:  v.AltPathStr.Get(ctx),
				RoundedBool: v.RoundedBool.Get(ctx),
			}, nil
		},
	)
}
