package components

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	iridiumContext "github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/field/attributes"
)

func RegisterDateTime[T core.Model]() {
	bootstrap.RegisterContextResolver[*DateTimeResolvable[T], *DateTimeConcrete, *iridiumContext.FieldContext[T]](
		resolvers.DateSelectorResolver,
		func(ctx *iridiumContext.FieldContext[T], i *DateTimeResolvable[T]) (*DateTimeConcrete, error) {
			dateTimeConcrete := &DateTimeConcrete{
				BaseFormFieldConcrete: i.BaseFormFieldResolvable.Resolve(ctx),
				ModeConst:             i.ModeConst.Get(ctx),
				CustomConfigMap:       i.CustomConfigMap.Get(ctx),
			}
			dateTimeConcrete.AttributesMap = attributes.GenerateLiveToggleFieldAttributes(
				i.BaseFormFieldResolvable, ctx,
			)
			return dateTimeConcrete, nil
		},
	)
}
