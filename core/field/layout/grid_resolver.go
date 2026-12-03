package layout

import (
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/internal/registry"
)

func RegisterGridResolvers[T core.Model]() {
	registerLayoutResolverOnce[*GridResolvable[T]](func() {
		registerGridResolvers[T]()
	})
}

func registerGridResolvers[T core.Model]() {
	registry.RegisterContextResolver[*GridResolvable[T], *GridConcrete, *ctxform.Field[T]](
		resolvers.GridResolver, func(ctx *ctxform.Field[T], v *GridResolvable[T]) (*GridConcrete, error) {
			return &GridConcrete{
				BaseFormFieldLayoutConcrete: registry.MustResolveConcreteWithContext[*field.BaseFormFieldLayoutResolvable[T], *field.BaseFormFieldLayoutConcrete, *ctxform.Field[T]](
					ctx, resolvers.BaseFormFieldLayoutResolver, v.BaseFormFieldLayoutResolvable,
				),
			}, nil
		},
	)
}
