package components

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/blocks/field"
	"github.com/iridiumgo/iridium/core/context/ctxPage"
	field2 "github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/attributes"
	"github.com/iridiumgo/iridium/core/types"
)

func RegisterRangeResolvers[T core.Model]() {
	registerRangeResolvers[T, float64]()
	registerRangeResolvers[T, int]()
}

func registerRangeResolvers[T core.Model, Val types.Value]() {
	bootstrap.RegisterContextResolver[*RangeResolvable[T, Val], *RangeConcrete, *ctxPage.Field[T]](
		resolvers.RangeResolver,
		func(ctx *ctxPage.Field[T], i *RangeResolvable[T, Val]) (*RangeConcrete, error) {
			concreteRange := &RangeConcrete{
				BaseFormFieldConcrete: i.BaseFormFieldResolvable.Resolve(ctx),
				RangeBlock: &field.RangeBlock{
					MaxFloat:  i.MaxFloat.Get(ctx),
					MinFloat:  i.MinFloat.Get(ctx),
					StepFloat: i.StepFloat.Get(ctx),
				},
			}
			concreteRange.FailedValidationBool, concreteRange.ValidationMessageArr = field2.RunFieldValidation(ctx, concreteRange.ValueArr, i.UserDefinedRules.GetRuleList(), concreteRange.GenerateImplicitRules())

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
