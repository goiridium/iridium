package fields

import (
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/internal/registry"
)

func RegisterCustomResolvers[T core.Model]() {
	registerComponentResolverOnce[*CustomResolvable[T]](func() {
		registerCustomResolver[T]()
	})
}

func registerCustomResolver[T core.Model]() {
	// Resolvable -> Concrete
	registry.RegisterContextResolver[*CustomResolvable[T], *CustomConcrete, *ctxform.Field[T]](
		resolvers.CustomResolver, func(ctx *ctxform.Field[T], v *CustomResolvable[T]) (*CustomConcrete, error) {
			cc := &CustomConcrete{
				BaseFormFieldConcrete: v.BaseFormFieldResolvable.Resolve(ctx),
				TemplComponent:        v.TemplComponent.Get(ctx),
				ClearsWhenOmittedBool: v.ClearsWhenOmittedBool,
			}
			cc.Validate(ctx.Rule(), cc.ValueArr, v.UserDefinedRules.GetRules(), cc.GenerateImplicitRules())
			return cc, nil
		},
	)
}
