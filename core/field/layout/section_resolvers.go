package layout

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	iridiumContext "github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/field"
)

func RegisterSectionResolvers[T any]() {
	bootstrap.RegisterContextResolver[*SectionResolvable[T], *SectionConcrete, *iridiumContext.FieldContext[T]](
		resolvers.SectionResolver,
		func(ctx *iridiumContext.FieldContext[T], v *SectionResolvable[T]) (*SectionConcrete, error) {
			return &SectionConcrete{
				BaseFormFieldLayoutConcrete: bootstrap.MustResolveConcreteWithContext[*field.BaseFormFieldLayoutResolvable[T], *field.BaseFormFieldLayoutConcrete, *iridiumContext.FieldContext[T]](
					ctx, resolvers.BaseFormFieldLayoutResolver, v.BaseFormFieldLayoutResolvable,
				),
				DescriptionStr:        v.DescriptionStr.Get(ctx),
				LateralBool:           v.LateralBool.Get(ctx),
				CollapsableBool:       v.CollapsableBool.Get(ctx),
				StartCollapsedBool:    v.StartCollapsedBool.Get(ctx),
				CollapseDurationMsInt: v.CollapseDurationMsInt.Get(ctx),
				CollapseMinPxInt:      v.CollapseMinPxInt.Get(ctx),
				NoHeaderBool:          v.NoHeaderBool.Get(ctx),
			}, nil
		},
	)
}
