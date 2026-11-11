package components

import (
	"github.com/goiridium/iridium/bootstrap"
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/blocks/bfield"
	"github.com/goiridium/iridium/core/context/ctxForm"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/attributes"
	"github.com/goiridium/iridium/core/rules"
	"github.com/goiridium/iridium/core/types"
)

func registerRangeResolvers[T core.Model, Val types.Value]() {
	registerComponentResolverOnce[*RangeResolvable[T, Val]](func() {
		registerRangeResolver[T, Val]()
	})
}

func registerRangeResolver[T core.Model, Val types.Value]() {
	bootstrap.RegisterContextResolver[*RangeResolvable[T, Val], *RangeConcrete, *ctxForm.Field[T]](
		resolvers.RangeResolver,
		func(ctx *ctxForm.Field[T], i *RangeResolvable[T, Val]) (*RangeConcrete, error) {
			return resolveRange(ctx, i.BaseFormFieldResolvable.Resolve(ctx), i.RangeBlockResolvable, i.UserDefinedRules.GetRules())
		},
	)
}

func resolveRange[C fieldContext](ctx C, base *field.BaseFormFieldConcrete, block *bfield.RangeBlockResolvable[C], rules []rules.IRule) (*RangeConcrete, error) {
	concreteRange := &RangeConcrete{
		BaseFormFieldConcrete: base,
		RangeBlock: &bfield.RangeBlock{
			MaxFloat:  block.MaxVal.Get(ctx),
			MinFloat:  block.MinVal.Get(ctx),
			StepFloat: block.StepVal.Get(ctx),
		},
	}
	concreteRange.Validate(ctx, concreteRange.ValueArr, rules, concreteRange.GenerateImplicitRules())

	if !concreteRange.DisabledBool && !concreteRange.ReadOnlyBool {
		var err error
		concreteRange.AttributesMap, err = attributes.GenerateLiveToggleFieldAttributes(concreteRange.BaseFormFieldConcrete, ctx)
		if err != nil {
			return nil, err
		}
	}
	return concreteRange, nil
}
