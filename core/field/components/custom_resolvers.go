package components

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
)

func RegisterCustomResolvers[T core.Model]() {
	registerComponentResolverOnce[*CustomResolvable[T]](func() {
		registerCustomResolver[T]()
	})
}

func registerCustomResolver[T core.Model]() {
	// Resolvable -> Concrete
	bootstrap.RegisterContextResolver[*CustomResolvable[T], *CustomConcrete, *ctxForm.Field[T]](
		resolvers.CustomResolver, func(ctx *ctxForm.Field[T], v *CustomResolvable[T]) (*CustomConcrete, error) {
			cc := &CustomConcrete{
				BaseFormFieldConcrete: v.BaseFormFieldResolvable.Resolve(ctx),
				TemplComponent:        v.TemplComponent.Get(ctx),
				ClearsWhenOmittedBool: v.ClearsWhenOmittedBool,
			}
			cc.Validate(ctx, cc.ValueArr, v.UserDefinedRules.GetRules(), cc.GenerateImplicitRules())
			return cc, nil
		},
	)
}
