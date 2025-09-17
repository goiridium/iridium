package components

import (
	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/resolvers"
	iridiumContext "github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/field/attributes"
)

func RegisterDateTime[T any]() {
	bootstrap.RegisterContextResolver[*DateTimeResolvable[T], *DateTimeConcrete, *iridiumContext.FieldContext[T]](
		resolvers.DateSelectorResolver,
		func(ctx *iridiumContext.FieldContext[T], i *DateTimeResolvable[T]) (*DateTimeConcrete, error) {
			switchConcrete := &DateTimeConcrete{
				BaseFormFieldConcrete: *i.BaseFormFieldResolvable.Resolve(ctx),
			}
			switchConcrete.AttributesMap = attributes.GenerateLiveToggleFieldAttributes(&i.BaseFormFieldResolvable, ctx)
			return switchConcrete, nil
		},
	)
}
