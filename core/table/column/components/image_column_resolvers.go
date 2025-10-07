package components

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context"
)

func RegisterImageColumnResolvers[T any]() {
	bootstrap.RegisterContextResolver[*ImageColumnResolvable[T], *ImageColumnConcrete, *context.ColumnContext](
		resolvers.ImageColumnResolver,
		func(ctx *context.ColumnContext, v *ImageColumnResolvable[T]) (*ImageColumnConcrete, error) {
			return &ImageColumnConcrete{
				ColumConcrete: *v.ColumnResolvable.Resolve(ctx),
				PathStr:       v.PathStr.Get(ctx),
				AltPathStr:    v.AltPathStr.Get(ctx),
				RoundedBool:   v.RoundedBool.Get(ctx),
			}, nil
		},
	)
}
