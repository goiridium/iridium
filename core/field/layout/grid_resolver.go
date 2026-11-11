package layout

import (
	"github.com/goiridium/iridium/bootstrap"
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxForm"
	"github.com/goiridium/iridium/core/field"
)

func RegisterGridResolvers[T core.Model]() {
	registerLayoutResolverOnce[*GridResolvable[T]](func() {
		registerGridResolvers[T]()
	})
}

func registerGridResolvers[T core.Model]() {
	bootstrap.RegisterContextResolver[*GridResolvable[T], *GridConcrete, *ctxForm.Field[T]](
		resolvers.GridResolver, func(ctx *ctxForm.Field[T], v *GridResolvable[T]) (*GridConcrete, error) {
			return &GridConcrete{
				BaseFormFieldLayoutConcrete: bootstrap.MustResolveConcreteWithContext[*field.BaseFormFieldLayoutResolvable[T], *field.BaseFormFieldLayoutConcrete, *ctxForm.Field[T]](
					ctx, resolvers.BaseFormFieldLayoutResolver, v.BaseFormFieldLayoutResolvable,
				),
			}, nil
		},
	)
}
