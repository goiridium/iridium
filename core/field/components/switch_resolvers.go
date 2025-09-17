package components

import (
	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/resolvers"
	iridiumContext "github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/field/attributes"
)

func RegisterSwitch[T any]() {
	bootstrap.RegisterContextResolver[*SwitchResolvable[T], *SwitchConcrete, *iridiumContext.FieldContext[T]](
		resolvers.SwitchResolver,
		func(ctx *iridiumContext.FieldContext[T], i *SwitchResolvable[T]) (*SwitchConcrete, error) {
			switchConcrete := &SwitchConcrete{
				BaseFormFieldConcrete: *i.BaseFormFieldResolvable.Resolve(ctx),
				CheckBoxBool:          i.CheckBoxBool.Get(ctx),
			}
			switchConcrete.AttributesMap = attributes.GenerateLiveToggleFieldAttributes(&i.BaseFormFieldResolvable, ctx)
			return switchConcrete, nil
		},
	)
}
