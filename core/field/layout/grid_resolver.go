package layout

import (
	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/resolvers"
	iridiumContext "github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/field"
)

func RegisterGridResolvers[T any]() {
	bootstrap.RegisterContextResolver[*GridResolvable[T], *GridConcrete, *iridiumContext.FieldContext[T]](
		resolvers.GridResolver, func(ctx *iridiumContext.FieldContext[T], v *GridResolvable[T]) (*GridConcrete, error) {
			return &GridConcrete{
				BaseFormFieldLayoutConcrete: *bootstrap.MustResolveConcreteWithContext[*field.BaseFormFieldLayoutResolvable[T], *field.BaseFormFieldLayoutConcrete, *iridiumContext.FieldContext[T]](
					ctx, resolvers.BaseFormFieldLayoutResolver, &v.BaseFormFieldLayoutResolvable,
				),
			}, nil
		},
	)
}
