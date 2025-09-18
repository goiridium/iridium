package components

import (
	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/resolvers"
	iridiumContext "github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/field/attributes"
)

func RegisterRangeResolvers[T any]() {
	bootstrap.RegisterContextResolver[*RangeResolvable[T], *RangeConcrete, *iridiumContext.FieldContext[T]](
		resolvers.RangeResolver,
		func(ctx *iridiumContext.FieldContext[T], i *RangeResolvable[T]) (*RangeConcrete, error) {
			concreteRange := &RangeConcrete{
				BaseFormFieldConcrete: *i.BaseFormFieldResolvable.Resolve(ctx),
				MaxFloat:              i.MaxFloat.Get(ctx),
				MinFloat:              i.MinFloat.Get(ctx),
				StepFloat:             i.StepFloat.Get(ctx),
			}
			concreteRange.AttributesMap = attributes.GenerateLiveFieldAttributes(&i.BaseFormFieldResolvable, ctx)
			return concreteRange, nil
		},
	)
}
