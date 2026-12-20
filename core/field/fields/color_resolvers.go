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

func RegisterColorResolvers[T core.Model]() {
	registerColorResolvers[T]()
}

func registerColorResolvers[T core.Model]() {
	registerComponentResolverOnce[*ColorResolvable[T]](func() {
		registerColorResolver[T]()
	})
}

func registerColorResolver[T core.Model]() {
	registry.RegisterContextResolver[*ColorResolvable[T], *ColorConcrete, *ctxform.Field[T]](
		resolvers.ColorResolver,
		func(ctx *ctxform.Field[T], i *ColorResolvable[T]) (*ColorConcrete, error) {
			return resolveColor(ctx, i.BaseFormFieldResolvable.Resolve(ctx), i.ColorBlockResolvable, i.UserDefinedRules.GetRules())
		},
	)
}

func resolveColor[C fieldContext](ctx C, base *field.BaseFormFieldConcrete, block *bfield.ColorBlockResolvable[C], rules []rules.IRule) (*ColorConcrete, error) {
	concreteColor := &ColorConcrete{
		BaseFormFieldConcrete: base,
		ColorBlock:            &bfield.ColorBlock{},
	}
	concreteColor.Validate(ctx.Rule(), concreteColor.ValueArr, rules, concreteColor.GenerateImplicitRules())

	if !concreteColor.DisabledBool && !concreteColor.ReadOnlyBool {
		var err error
		concreteColor.AttributesMap, err = attributes.GenerateLiveToggleFieldAttributes(concreteColor.BaseFormFieldConcrete, ctx)
		if err != nil {
			return nil, err
		}
	}
	return concreteColor, nil
}
