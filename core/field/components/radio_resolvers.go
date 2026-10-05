package components

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/blocks/bfield"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/field/attributes"
	"github.com/iridiumgo/iridium/core/types"
)

func RegisterRadio[T core.Model]() {
	registerRadio[T, string]()
}

func registerRadio[T core.Model, Val types.Value]() {
	registerComponentResolverOnce[*RadioResolvable[T, Val]](func() {
		registerRadioResolver[T, Val]()
	})
}

func registerRadioResolver[T core.Model, Val types.Value]() {
	bootstrap.RegisterContextResolver[*RadioResolvable[T, Val], *RadioConcrete, *ctxForm.Field[T]](
		resolvers.RadioResolver,
		func(ctx *ctxForm.Field[T], i *RadioResolvable[T, Val]) (*RadioConcrete, error) {
			radioConcrete := &RadioConcrete{
				BaseFormFieldConcrete: i.BaseFormFieldResolvable.Resolve(ctx),
				RadioBlock: &bfield.RadioBlock{
					OptionsMap:          collections.OrEmpty(i.OptionsArr.Get(ctx)),
					OptionAttributesMap: i.OptionAttributes.Get(ctx),
					DescriptionsMap:     i.DescriptionsArr.Get(ctx),
					GroupedBool:         i.GroupedBool.Get(ctx),
					MultipleBool:        i.MultipleBool.Get(ctx),
				},
			}
			radioConcrete.Validate(ctx, radioConcrete.ValueArr, i.UserDefinedRules.GetRules(), radioConcrete.GenerateImplicitRules())

			if !radioConcrete.DisabledBool && !radioConcrete.ReadOnlyBool {
				var err error
				radioConcrete.AttributesMap, err = attributes.GenerateLiveToggleFieldAttributes(radioConcrete.BaseFormFieldConcrete, ctx)
				if err != nil {
					return nil, err
				}
			}
			return radioConcrete, nil
		},
	)

}
