package tabs

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/page"
	"github.com/iridiumgo/iridium/core/field"
)

func RegisterTabsResolvers[T core.Model]() {
	bootstrap.RegisterContextResolver[*TabContainerResolvable[T], *TabContainerConcrete, *page.FieldContext[T]](
		resolvers.TabContainerResolver,
		func(ctx *page.FieldContext[T], v *TabContainerResolvable[T]) (*TabContainerConcrete, error) {
			return &TabContainerConcrete{
				BaseFormFieldLayoutConcrete: bootstrap.MustResolveConcreteWithContext[*field.BaseFormFieldLayoutResolvable[T], *field.BaseFormFieldLayoutConcrete, *page.FieldContext[T]](
					ctx, resolvers.BaseFormFieldLayoutResolver, v.BaseFormFieldLayoutResolvable,
				),
				DefaultTabStr: v.DefaultTabStr.Get(ctx),
				AsideBool:     v.AsideBool.Get(ctx),
			}, nil
		},
	)
}
