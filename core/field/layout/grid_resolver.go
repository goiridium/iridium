package layout

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxPage"
	"github.com/iridiumgo/iridium/core/field"
)

func RegisterGridResolvers[T core.Model]() {
	bootstrap.RegisterContextResolver[*GridResolvable[T], *GridConcrete, *ctxPage.FieldContext[T]](
		resolvers.GridResolver, func(ctx *ctxPage.FieldContext[T], v *GridResolvable[T]) (*GridConcrete, error) {
			return &GridConcrete{
				BaseFormFieldLayoutConcrete: bootstrap.MustResolveConcreteWithContext[*field.BaseFormFieldLayoutResolvable[T], *field.BaseFormFieldLayoutConcrete, *ctxPage.FieldContext[T]](
					ctx, resolvers.BaseFormFieldLayoutResolver, v.BaseFormFieldLayoutResolvable,
				),
			}, nil
		},
	)
}
