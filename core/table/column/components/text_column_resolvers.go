package components

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context"
)

func RegisterTextColumnResolvers[T any]() {
	bootstrap.RegisterContextResolver[*TextColumnResolvable[T], *TextColumnConcrete[T], *context.ColumnContext](
		resolvers.TextColumnResolver,
		func(ctx *context.ColumnContext, v *TextColumnResolvable[T]) (*TextColumnConcrete[T], error) {
			return &TextColumnConcrete[T]{
				ColumConcrete: *v.ColumnResolvable.Resolve(ctx),
			}, nil
		},
	)
}
