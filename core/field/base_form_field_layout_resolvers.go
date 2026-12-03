package field

import (
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/internal/registry"
)

func RegisterBaseFormFieldLayoutResolvers[T core.Model]() {
	registerFieldResolverOnce[*BaseFormFieldLayoutResolvable[T]](func() {
		registerBaseFormFieldLayoutResolvers[T]()
	})
}

func registerBaseFormFieldLayoutResolvers[T core.Model]() {
	registry.RegisterContextResolver[*BaseFormFieldLayoutResolvable[T], *BaseFormFieldLayoutConcrete, *ctxform.Field[T]](
		resolvers.BaseFormFieldLayoutResolver,
		func(ctx *ctxform.Field[T], brfl *BaseFormFieldLayoutResolvable[T]) (*BaseFormFieldLayoutConcrete, error) {
			// The resolved subfields in the Field and FieldMap variables are set elsewhere.
			// We can't resolve them in here because each individual fields needs to create its own context.
			// If we tried to resolve them here, then we'd end up only able to use the ctx for the layout
			// to resolve sub fields, which breaks a lot of functionality.
			// So we insert the final resolved fields inside the lifecycle.go resolution method. Not ideal, but its the way it is.
			base, err := registry.ResolveConcreteWithContext[*BaseFormFieldResolvable[T], *BaseFormFieldConcrete, *ctxform.Field[T]](
				ctx, resolvers.BaseFormFieldResolver, brfl.BaseFormFieldResolvable,
			)
			if err != nil {
				return nil, err
			}
			return &BaseFormFieldLayoutConcrete{
				BaseFormFieldConcrete: *base,
				GridColumnMap:         brfl.SchemaColumnsArr.Get(ctx),
				Fields:                nil,
			}, nil
		},
	)
}
