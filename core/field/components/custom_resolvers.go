package components

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
)

func RegisterCustomResolvers[T core.Model]() {
	// Resolvable -> Concrete
	bootstrap.RegisterContextResolver[*CustomResolvable[T], *CustomConcrete, *context.FieldContext[T]](
		resolvers.CustomResolver, func(ctx *context.FieldContext[T], v *CustomResolvable[T]) (*CustomConcrete, error) {
			return &CustomConcrete{
				BaseFormFieldConcrete: v.BaseFormFieldResolvable.Resolve(ctx),
				TemplComponent:        v.TemplComponent.Get(ctx),
			}, nil
		},
	)
}
