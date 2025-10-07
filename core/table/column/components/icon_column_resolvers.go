package components

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context"
)

func RegisterIconColumnResolvers[T any]() {
	bootstrap.RegisterContextResolver[*IconColumnResolvable[T], *IconColumnConcrete, *context.ColumnContext](
		resolvers.IconColumnResolver,
		func(ctx *context.ColumnContext, v *IconColumnResolvable[T]) (*IconColumnConcrete, error) {
			return &IconColumnConcrete{
				ColumConcrete: *v.ColumnResolvable.Resolve(ctx),
				IconObj:       v.IconObj.Get(ctx),
			}, nil
		},
	)

}
