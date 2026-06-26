package components

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/blocks/bfield"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/field/attributes"
	"github.com/iridiumgo/iridium/core/types"
)

func RegisterRangeResolvers[T core.Model]() {
	registerRangeResolvers[T, float64]()
}

func registerRangeResolvers[T core.Model, Val types.Value]() {
	registerComponentResolverOnce[*RangeResolvable[T, Val]](func() {
		registerRangeResolver[T, Val]()
	})
}

func registerRangeResolver[T core.Model, Val types.Value]() {
	bootstrap.RegisterContextResolver[*RangeResolvable[T, Val], *RangeConcrete, *ctxForm.Field[T]](
		resolvers.RangeResolver,
		func(ctx *ctxForm.Field[T], i *RangeResolvable[T, Val]) (*RangeConcrete, error) {
			concreteRange := &RangeConcrete{
				BaseFormFieldConcrete: i.BaseFormFieldResolvable.Resolve(ctx),
				RangeBlock: &bfield.RangeBlock{
					MaxFloat:  i.MaxVal.Get(ctx),
					MinFloat:  i.MinVal.Get(ctx),
					StepFloat: i.StepVal.Get(ctx),
				},
			}
			concreteRange.Validate(ctx, concreteRange.ValueArr, i.UserDefinedRules.GetRuleList(), concreteRange.GenerateImplicitRules())

			if !concreteRange.DisabledBool && !concreteRange.ReadOnlyBool {
				var err error
				concreteRange.AttributesMap, err = attributes.GenerateLiveToggleFieldAttributes(concreteRange.BaseFormFieldConcrete, ctx)
				if err != nil {
					return nil, err
				}
			}
			return concreteRange, nil
		},
	)
}
