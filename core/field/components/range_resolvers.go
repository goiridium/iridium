package components

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/blocks/field"
	iridiumContext "github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/field/attributes"
)

func RegisterRangeResolvers[T core.Model]() {
	bootstrap.RegisterContextResolver[*RangeResolvable[T], *RangeConcrete, *iridiumContext.FieldContext[T]](
		resolvers.RangeResolver,
		func(ctx *iridiumContext.FieldContext[T], i *RangeResolvable[T]) (*RangeConcrete, error) {
			concreteRange := &RangeConcrete{
				BaseFormFieldConcrete: i.BaseFormFieldResolvable.Resolve(ctx),
				RangeBlock: &field.RangeBlock{
					MaxFloat:  i.MaxFloat.Get(ctx),
					MinFloat:  i.MinFloat.Get(ctx),
					StepFloat: i.StepFloat.Get(ctx),
				},
			}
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
