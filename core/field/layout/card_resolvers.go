package layout

import (
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/internal/registry"
)

func RegisterCardResolvers[T core.Model]() {
	registerLayoutResolverOnce[*CardResolvable[T]](func() {
		registerCardResolvers[T]()
	})
}

func registerCardResolvers[T core.Model]() {
	registry.RegisterContextResolver[*CardResolvable[T], *CardConcrete, *ctxform.Field[T]](
		resolvers.CardResolver,
		func(ctx *ctxform.Field[T], v *CardResolvable[T]) (*CardConcrete, error) {
			return &CardConcrete{
				BaseFormFieldLayoutConcrete: registry.MustResolveConcreteWithContext[*field.BaseFormFieldLayoutResolvable[T], *field.BaseFormFieldLayoutConcrete, *ctxform.Field[T]](
					ctx, resolvers.BaseFormFieldLayoutResolver, v.BaseFormFieldLayoutResolvable,
				),
				DescriptionStr:        v.DescriptionStr.Get(ctx),
				InlineBool:            v.InlineBool.Get(ctx),
				AsideBool:             v.AsideBool.Get(ctx),
				CollapsibleBool:       v.CollapsibleBool.Get(ctx),
				StartCollapsedBool:    v.StartCollapsedBool.Get(ctx),
				CollapseDurationMsInt: v.CollapseDurationMsInt.Get(ctx),
				CollapseMinPxInt:      v.CollapseMinPxInt.Get(ctx),
				NoHeaderBool:          v.NoHeaderBool.Get(ctx),
				HeaderPositionStr:     v.HeaderPositionStr.Get(ctx),
			}, nil
		},
	)
}
