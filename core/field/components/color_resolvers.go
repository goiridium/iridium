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

func RegisterColorResolvers[T core.Model]() {
	registerColorResolvers[T, string]()
}

func registerColorResolvers[T core.Model, Val types.StateValue]() {
	registerComponentResolverOnce[*ColorResolvable[T, Val]](func() {
		registerColorResolver[T, Val]()
	})
}

func registerColorResolver[T core.Model, Val types.StateValue]() {
	bootstrap.RegisterContextResolver[*ColorResolvable[T, Val], *ColorConcrete, *ctxForm.Field[T]](
		resolvers.ColorResolver,
		func(ctx *ctxForm.Field[T], i *ColorResolvable[T, Val]) (*ColorConcrete, error) {
			concreteColor := &ColorConcrete{
				BaseFormFieldConcrete: i.BaseFormFieldResolvable.Resolve(ctx),
				ColorBlock:            &bfield.ColorBlock{},
			}
			concreteColor.Validate(ctx, concreteColor.ValueArr, i.UserDefinedRules.GetRuleList(), concreteColor.GenerateImplicitRules())

			if !concreteColor.DisabledBool && !concreteColor.ReadOnlyBool {
				var err error
				concreteColor.AttributesMap, err = attributes.GenerateLiveToggleFieldAttributes(concreteColor.BaseFormFieldConcrete, ctx)
				if err != nil {
					return nil, err
				}
			}
			return concreteColor, nil
		},
	)
}
