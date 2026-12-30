package columns

import (
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/internal/viewname"
)

func RegisterImageColumnResolvers[T core.Model]() {
	registerTableColumnResolverOnce[*ImageColumnResolvable[T]](func() {
		registerImageColumnResolvers[T]()
	})
}

func registerImageColumnResolvers[T core.Model]() {

	// Resolvable -> Concrete
	registry.RegisterContextResolver[*ImageColumnResolvable[T], *ImageColumnConcrete[T], *ctxdriver.Column](
		resolvers.ImageColumnResolver,
		func(ctx *ctxdriver.Column, v *ImageColumnResolvable[T]) (*ImageColumnConcrete[T], error) {
			return &ImageColumnConcrete[T]{
				ColumnConcrete:            *v.ColumnResolvable.Resolve(ctx),
				ImageColumnCellResolvable: v.ImageColumnCellResolvable,
			}, nil
		},
	)

	// Concrete -> Instance - Used for cell level resolution
	registry.RegisterContextResolver[*ImageColumnConcrete[T], *ImageColumnInstance[T], *ctxdriver.TableCell[T]](
		resolvers.ImageColumnResolver,
		func(ctx *ctxdriver.TableCell[T], v *ImageColumnConcrete[T]) (*ImageColumnInstance[T], error) {
			return &ImageColumnInstance[T]{
				ColumnInstance:          *v.ColumnConcrete.Resolve(ctx),
				ImageColumnCellConcrete: *v.ImageColumnCellResolvable.Resolve(ctx),
			}, nil
		},
	)

	// Cell Resolvers
	registry.RegisterContextResolver[*ImageColumnCellResolvable[T], *ImageColumnCellConcrete, *ctxdriver.TableCell[T]](
		resolvers.ImageColumnResolver,
		func(ctx *ctxdriver.TableCell[T], v *ImageColumnCellResolvable[T]) (*ImageColumnCellConcrete, error) {
			return &ImageColumnCellConcrete{
				PathStr:     v.PathStr.Get(ctx),
				AltPathStr:  v.AltPathStr.Get(ctx),
				RoundedBool: v.RoundedBool.Get(ctx),
			}, nil
		},
	)

	// The view for the column's own instance type, so one model's column
	// view can still be overridden.
	registerInstanceView(viewname.ImageColumn, (*ImageColumnInstance[T]).cell)
}
