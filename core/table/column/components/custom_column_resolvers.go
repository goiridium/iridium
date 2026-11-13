package components

import (
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/bootstrap/views"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxDriver"
	"github.com/goiridium/iridium/internal/registry"
)

func RegisterCustomColumnResolvers[T core.Model]() {
	registerTableColumnResolverOnce[*CustomColumnResolvable[T]](func() {
		registerCustomColumnResolvers[T]()
	})
}

func registerCustomColumnResolvers[T core.Model]() {
	// Resolvable -> Concrete
	registry.RegisterContextResolver[*CustomColumnResolvable[T], *CustomColumnConcrete[T], *ctxDriver.Column](
		resolvers.CustomColumnResolver,
		func(ctx *ctxDriver.Column, v *CustomColumnResolvable[T]) (*CustomColumnConcrete[T], error) {
			return &CustomColumnConcrete[T]{
				ColumnConcrete:             *v.ColumnResolvable.Resolve(ctx),
				CustomColumnCellResolvable: v.CustomColumnCellResolvable,
			}, nil
		},
	)
	// Concrete -> Instance - For cell level resolution
	registry.RegisterContextResolver[*CustomColumnConcrete[T], *CustomColumnInstance[T], *ctxDriver.TableCell[T]](
		resolvers.CustomColumnResolver,
		func(ctx *ctxDriver.TableCell[T], v *CustomColumnConcrete[T]) (*CustomColumnInstance[T], error) {
			return &CustomColumnInstance[T]{
				ColumnInstance:           *v.ColumnConcrete.Resolve(ctx),
				CustomColumnCellConcrete: *v.CustomColumnCellResolvable.Resolve(ctx),
			}, nil
		},
	)

	// Cell Resolvers
	registry.RegisterContextResolver[*CustomColumnCellResolvable[T], *CustomColumnCellConcrete, *ctxDriver.TableCell[T]](
		resolvers.CustomColumnResolver,
		func(ctx *ctxDriver.TableCell[T], v *CustomColumnCellResolvable[T]) (*CustomColumnCellConcrete, error) {
			return &CustomColumnCellConcrete{
				TemplComponent: v.TemplComponent.Get(ctx),
			}, nil
		},
	)

	// The view for the column's own instance type, so one model's column
	// view can still be overridden.
	registerInstanceView(views.CustomColumn, (*CustomColumnInstance[T]).cell)
}
