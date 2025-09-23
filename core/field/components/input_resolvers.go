package components

import (
	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/resolvers"
	iridiumContext "github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/field/attributes"
)

func RegisterInput[T any]() {
	bootstrap.RegisterContextResolver[*InputResolvable[T], *InputConcrete, *iridiumContext.FieldContext[T]](
		resolvers.InputResolver,
		func(ctx *iridiumContext.FieldContext[T], i *InputResolvable[T]) (*InputConcrete, error) {
			inputConcrete := &InputConcrete{
				BaseFormFieldConcrete: *i.BaseFormFieldResolvable.Resolve(ctx),
				TextStr:               i.TextStr.Get(ctx),
				ActionFn:              i.ActionFn.Get(ctx),
				DescriptionStr:        i.DescriptionStr.Get(ctx),
				InlineBool:            i.InlineBool.Get(ctx),
				PostfixIconObj:        i.PostfixIconObj.Get(ctx),
				PrefixIconObj:         i.PrefixIconObj.Get(ctx),
				TypeStr:               i.TypeStr.Get(ctx),
				ModeStr:               i.ModeStr.Get(ctx),
			}
			inputConcrete.AttributesMap = attributes.GenerateLiveFieldAttributes(&i.BaseFormFieldResolvable, ctx)
			return inputConcrete, nil
		},
	)
}
