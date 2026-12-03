package tabs

import (
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/internal/registry"
)

func RegisterTabsResolvers[T core.Model]() {
	registerTabResolverOnce[*TabContainerResolvable[T]](func() {
		registerTabsResolvers[T]()
	})
}

func registerTabsResolvers[T core.Model]() {
	registry.RegisterContextResolver[*TabContainerResolvable[T], *TabContainerConcrete, *ctxform.Field[T]](
		resolvers.TabContainerResolver,
		func(ctx *ctxform.Field[T], v *TabContainerResolvable[T]) (*TabContainerConcrete, error) {
			return &TabContainerConcrete{
				BaseFormFieldLayoutConcrete: registry.MustResolveConcreteWithContext[*field.BaseFormFieldLayoutResolvable[T], *field.BaseFormFieldLayoutConcrete, *ctxform.Field[T]](
					ctx, resolvers.BaseFormFieldLayoutResolver, v.BaseFormFieldLayoutResolvable,
				),
				DefaultTabStr: v.DefaultTabStr.Get(ctx),
				AsideBool:     v.AsideBool.Get(ctx),
			}, nil
		},
	)
}
