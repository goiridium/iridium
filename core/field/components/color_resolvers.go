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

func RegisterColorResolvers[T core.Model]() {
	registerColorResolvers[T, string]()
}

func registerColorResolvers[T core.Model, Val types.Value]() {
	registerComponentResolverOnce[*ColorResolvable[T, Val]](func() {
		registerColorResolver[T, Val]()
	})
}

func registerColorResolver[T core.Model, Val types.Value]() {
	bootstrap.RegisterContextResolver[*ColorResolvable[T, Val], *ColorConcrete, *ctxForm.Field[T]](
		resolvers.ColorResolver,
		func(ctx *ctxForm.Field[T], i *ColorResolvable[T, Val]) (*ColorConcrete, error) {
			return resolveColor(ctx, i.BaseFormFieldResolvable.Resolve(ctx), i.ColorBlockResolvable, i.UserDefinedRules.GetRules())
		},
	)
}

func resolveColor[C fieldContext](ctx C, base *field.BaseFormFieldConcrete, block *bfield.ColorBlockResolvable[C], rules []rules.IRule) (*ColorConcrete, error) {
	concreteColor := &ColorConcrete{
		BaseFormFieldConcrete: base,
		ColorBlock:            &bfield.ColorBlock{},
	}
	concreteColor.Validate(ctx, concreteColor.ValueArr, rules, concreteColor.GenerateImplicitRules())

	if !concreteColor.DisabledBool && !concreteColor.ReadOnlyBool {
		var err error
		concreteColor.AttributesMap, err = attributes.GenerateLiveToggleFieldAttributes(concreteColor.BaseFormFieldConcrete, ctx)
		if err != nil {
			return nil, err
		}
	}
	return concreteColor, nil
}
