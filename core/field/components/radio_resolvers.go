package components

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/blocks/field"
	iridiumContext "github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/field/attributes"
)

func RegisterRadio[T core.Model]() {
	bootstrap.RegisterContextResolver[*RadioResolvable[T], *RadioConcrete, *iridiumContext.FieldContext[T]](
		resolvers.RadioResolver,
		func(ctx *iridiumContext.FieldContext[T], i *RadioResolvable[T]) (*RadioConcrete, error) {
			radioConcrete := &RadioConcrete{
				BaseFormFieldConcrete: i.BaseFormFieldResolvable.Resolve(ctx),
				RadioBlock: &field.RadioBlock{
					OptionsMap:          i.OptionsArr.Get(ctx),
					OptionAttributesMap: i.OptionAttributes.Get(ctx),
					DescriptionsMap:     i.DescriptionsArr.Get(ctx),
					GroupedBool:         i.GroupedBool.Get(ctx),
				},
			}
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
