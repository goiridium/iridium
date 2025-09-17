package components

import (
	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/resolvers"
	iridiumContext "github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/field/attributes"
)

func RegisterRadio[T any]() {
	bootstrap.RegisterContextResolver[*RadioResolvable[T], *RadioConcrete, *iridiumContext.FieldContext[T]](
		resolvers.RadioResolver,
		func(ctx *iridiumContext.FieldContext[T], i *RadioResolvable[T]) (*RadioConcrete, error) {
			radioConcrete := &RadioConcrete{
				BaseFormFieldConcrete: *i.BaseFormFieldResolvable.Resolve(ctx),
				OptionsArr:            i.OptionsArr.Get(ctx),
				OptionAttributes:      i.OptionAttributes.Get(ctx),
			}
			radioConcrete.AttributesMap = attributes.GenerateLiveFieldAttributes(&i.BaseFormFieldResolvable, ctx)
			return radioConcrete, nil
		},
	)

}
