package tabs

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/logger"
)

func RegisterTabsResolvers[T any]() {
	bootstrap.RegisterContextResolver[*TabContainerResolvable[T], *TabContainerConcrete, *context.FieldContext[T]](
		resolvers.TabContainerResolver,
		func(ctx *context.FieldContext[T], v *TabContainerResolvable[T]) (*TabContainerConcrete, error) {
			var concreteTabs []*TabConcrete

			for _, tab := range v.TabsArr.Get(ctx) {
				resolvedTab, err := bootstrap.ResolveConcreteWithContext[*TabResolvable[T], *TabConcrete, *context.FieldContext[T]](
					ctx, resolvers.TabResolver, tab,
				)
				if err != nil {
					logger.Warn("Could not resolve a tab correctly: %v", err)
					return nil, err
				}
				concreteTabs = append(concreteTabs, resolvedTab)
			}

			return &TabContainerConcrete{
				BaseFormFieldLayoutConcrete: v.BaseFormFieldLayoutResolvable.Resolve(ctx),
				TabsArr:                     concreteTabs,
				DefaultTabStr:               v.DefaultTabStr.Get(ctx),
				AsideBool:                   v.AsideBool.Get(ctx),
			}, nil
		},
	)
}
