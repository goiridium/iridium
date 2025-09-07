package components

import (
	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/resolvers"
	iridiumContext "github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/field"
)

func RegisterInput[T any]() {
	bootstrap.RegisterNamedResolverWithContext[*InputResolvable[*iridiumContext.FieldContext[T]], *iridiumContext.FieldContext[T]](
		resolvers.InputResolver,
		func(ctx *iridiumContext.FieldContext[T], i *InputResolvable[*iridiumContext.FieldContext[T]]) (bootstrap.Resolvable, error) {
			return &InputConcrete{
				BaseFormFieldConcrete: bootstrap.ResolveNamedResolverWithContext[field.BaseFormFieldResolvable[*iridiumContext.FieldContext[T]], field.BaseFormFieldConcrete, *iridiumContext.FieldContext[T]](
					ctx, resolvers.BaseFormFieldResolver, i.BaseFormFieldResolvable,
				),
				TextStr:        i.TextStr.Get(ctx),
				ActionFn:       i.ActionFn.Get(ctx),
				DescriptionStr: i.DescriptionStr.Get(ctx),
				InlineBool:     i.InlineBool.Get(ctx),
				SuffixIconObj:  i.SuffixIconObj.Get(ctx),
				PrefixIconObj:  i.PrefixIconObj.Get(ctx),
			}, nil
		},
	)

}
