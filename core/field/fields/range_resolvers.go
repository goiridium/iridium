package fields

import (
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/blocks/bfield"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/attributes"
	"github.com/goiridium/iridium/core/rules"
	"github.com/goiridium/iridium/internal/registry"
)

func registerRangeResolvers[T core.Model]() {
	registerComponentResolverOnce[*RangeResolvable[T]](func() {
		registerRangeResolver[T]()
	})
}

func registerRangeResolver[T core.Model]() {
	registry.RegisterContextResolver[*RangeResolvable[T], *RangeConcrete, *ctxform.Field[T]](
		resolvers.RangeResolver,
		func(ctx *ctxform.Field[T], i *RangeResolvable[T]) (*RangeConcrete, error) {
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
	concreteRange.Validate(ctx.Rule(), concreteRange.ValueArr, rules, concreteRange.GenerateImplicitRules())

	if !concreteRange.DisabledBool && !concreteRange.ReadOnlyBool {
		var err error
		concreteRange.AttributesMap, err = attributes.GenerateLiveToggleFieldAttributes(concreteRange.BaseFormFieldConcrete, ctx)
		if err != nil {
			return nil, err
		}
	}
	return concreteRange, nil
}
