package layout

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	iridiumContext "github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/field"
)

func RegisterCardResolvers[T any]() {
	bootstrap.RegisterContextResolver[*CardResolvable[T], *CardConcrete, *iridiumContext.FieldContext[T]](
		resolvers.CardResolver,
		func(ctx *iridiumContext.FieldContext[T], v *CardResolvable[T]) (*CardConcrete, error) {
			return &CardConcrete{
				BaseFormFieldLayoutConcrete: bootstrap.MustResolveConcreteWithContext[*field.BaseFormFieldLayoutResolvable[T], *field.BaseFormFieldLayoutConcrete, *iridiumContext.FieldContext[T]](
					ctx, resolvers.BaseFormFieldLayoutResolver, v.BaseFormFieldLayoutResolvable,
				),
				DescriptionStr:        v.DescriptionStr.Get(ctx),
				LateralBool:           v.LateralBool.Get(ctx),
				LateralWrappedBool:    v.LateralWrappedBool.Get(ctx),
				CollapsableBool:       v.CollapsableBool.Get(ctx),
				StartCollapsedBool:    v.StartCollapsedBool.Get(ctx),
				CollapseDurationMsInt: v.CollapseDurationMsInt.Get(ctx),
				CollapseMinPxInt:      v.CollapseMinPxInt.Get(ctx),
				NoHeaderBool:          v.NoHeaderBool.Get(ctx),
				HeaderPositionStr:     v.HeaderPositionStr.Get(ctx),
			}, nil
		},
	)
}
