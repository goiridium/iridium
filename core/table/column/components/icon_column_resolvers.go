package components

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context"
)

func RegisterIconColumnResolvers[T any]() {
	// Resolvable -> Concrete
	bootstrap.RegisterContextResolver[*IconColumnResolvable[T], *IconColumnConcrete[T], *context.ColumnContext](
		resolvers.IconColumnResolver,
		func(ctx *context.ColumnContext, v *IconColumnResolvable[T]) (*IconColumnConcrete[T], error) {
			return &IconColumnConcrete[T]{
				ColumConcrete: *v.ColumnResolvable.Resolve(ctx),
				IconObj:       v.IconObj.Get(ctx),
			}, nil
		},
	)

	// Concrete -> Instance - for cell level resolution
	bootstrap.RegisterContextResolver[*IconColumnConcrete[T], *IconColumnInstance[T], *context.TableCellContext[T]](
		resolvers.IconColumnResolver,
		func(ctx *context.TableCellContext[T], v *IconColumnConcrete[T]) (*IconColumnInstance[T], error) {
			return &IconColumnInstance[T]{
				ColumnInstance: *v.ColumConcrete.Resolve(ctx),
			}, nil
		},
	)
}
