package components

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
)

func RegisterCustomColumnResolvers[T core.Model]() {
	registerTableColumnResolverOnce[*CustomColumnResolvable[T]](func() {
		registerCustomColumnResolvers[T]()
	})
}

func registerCustomColumnResolvers[T core.Model]() {
	// Resolvable -> Concrete
	bootstrap.RegisterContextResolver[*CustomColumnResolvable[T], *CustomColumnConcrete[T], *ctxDriver.Column](
		resolvers.CustomColumnResolver,
		func(ctx *ctxDriver.Column, v *CustomColumnResolvable[T]) (*CustomColumnConcrete[T], error) {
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

	// The view for the column's own instance type, so one model's column
	// view can still be overridden.
	registerInstanceView(views.CustomColumn, (*CustomColumnInstance[T]).cell)
}
