package components

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	iridiumContext "github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/field/attributes"
)

func RegisterRadio[T core.Model]() {
	bootstrap.RegisterContextResolver[*RadioResolvable[T], *RadioConcrete, *iridiumContext.FieldContext[T]](
		resolvers.RadioResolver,
		func(ctx *iridiumContext.FieldContext[T], i *RadioResolvable[T]) (*RadioConcrete, error) {
			radioConcrete := &RadioConcrete{
				BaseFormFieldConcrete: i.BaseFormFieldResolvable.Resolve(ctx),
				OptionsArr:            i.OptionsArr.Get(ctx),
				OptionAttributes:      i.OptionAttributes.Get(ctx),
				DescriptionsArr:       i.DescriptionsArr.Get(ctx),
				GroupedBool:           i.GroupedBool.Get(ctx),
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
