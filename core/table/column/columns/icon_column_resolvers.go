package columns

import (
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/internal/viewname"
)

func RegisterIconColumnResolvers[T core.Model]() {
	registerTableColumnResolverOnce[*IconColumnResolvable[T]](func() {
		registerIconColumnResolvers[T]()
	})
}

func registerIconColumnResolvers[T core.Model]() {
	// Resolvable -> Concrete
	registry.RegisterContextResolver[*IconColumnResolvable[T], *IconColumnConcrete[T], *ctxdriver.Column](
		resolvers.IconColumnResolver,
		func(ctx *ctxdriver.Column, v *IconColumnResolvable[T]) (*IconColumnConcrete[T], error) {
			return &IconColumnConcrete[T]{
				ColumnConcrete:           *v.ColumnResolvable.Resolve(ctx),
				IconColumnCellResolvable: v.IconColumnCellResolvable,
			}, nil
		},
	)

	// Concrete -> Instance - for cell level resolution
	registry.RegisterContextResolver[*IconColumnConcrete[T], *IconColumnInstance[T], *ctxdriver.TableCell[T]](
		resolvers.IconColumnResolver,
		func(ctx *ctxdriver.TableCell[T], v *IconColumnConcrete[T]) (*IconColumnInstance[T], error) {
			return &IconColumnInstance[T]{
				ColumnInstance:         *v.ColumnConcrete.Resolve(ctx),
				IconColumnCellConcrete: *v.IconColumnCellResolvable.Resolve(ctx),
			}, nil
		},
	)

	// Cell Resolvers
	registry.RegisterContextResolver[*IconColumnCellResolvable[T], *IconColumnCellConcrete, *ctxdriver.TableCell[T]](
		resolvers.IconColumnResolver,
		func(ctx *ctxdriver.TableCell[T], v *IconColumnCellResolvable[T]) (*IconColumnCellConcrete, error) {
			return &IconColumnCellConcrete{
				IconObj: v.IconObj.Get(ctx),
			}, nil
		},
	)

	// The view for the column's own instance type, so one model's column
	// view can still be overridden.
	registerInstanceView(viewname.IconColumn, (*IconColumnInstance[T]).cell)
}
