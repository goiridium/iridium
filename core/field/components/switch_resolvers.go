package components

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	iridiumContext "github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/field/attributes"
	"github.com/iridiumgo/iridium/core"
)

func RegisterSwitch[T core.Model]() {
	bootstrap.RegisterContextResolver[*SwitchResolvable[T], *SwitchConcrete, *iridiumContext.FieldContext[T]](
		resolvers.SwitchResolver,
		func(ctx *iridiumContext.FieldContext[T], i *SwitchResolvable[T]) (*SwitchConcrete, error) {
			switchConcrete := &SwitchConcrete{
				BaseFormFieldConcrete: i.BaseFormFieldResolvable.Resolve(ctx),
				CheckBoxBool:          i.CheckBoxBool.Get(ctx),
			}
			switchConcrete.AttributesMap = attributes.GenerateLiveToggleFieldAttributes(i.BaseFormFieldResolvable, ctx)
			return switchConcrete, nil
		},
	)
}
