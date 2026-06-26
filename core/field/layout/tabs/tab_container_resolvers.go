package tabs

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/field"
)

func RegisterTabsResolvers[T core.Model]() {
	registerTabResolverOnce[*TabContainerResolvable[T]](func() {
		registerTabsResolvers[T]()
	})
}

func registerTabsResolvers[T core.Model]() {
	bootstrap.RegisterContextResolver[*TabContainerResolvable[T], *TabContainerConcrete, *ctxForm.Field[T]](
		resolvers.TabContainerResolver,
		func(ctx *ctxForm.Field[T], v *TabContainerResolvable[T]) (*TabContainerConcrete, error) {
			return &TabContainerConcrete{
				BaseFormFieldLayoutConcrete: bootstrap.MustResolveConcreteWithContext[*field.BaseFormFieldLayoutResolvable[T], *field.BaseFormFieldLayoutConcrete, *ctxForm.Field[T]](
					ctx, resolvers.BaseFormFieldLayoutResolver, v.BaseFormFieldLayoutResolvable,
				),
				DefaultTabStr: v.DefaultTabStr.Get(ctx),
				AsideBool:     v.AsideBool.Get(ctx),
			}, nil
		},
	)
}
