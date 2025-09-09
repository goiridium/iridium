package components

import (
	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/resolvers"
	iridiumContext "github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/field"
)

func RegisterSelectResolvers[T any]() {
	bootstrap.RegisterContextResolver[*SelectResolvable[T], *SelectConcrete, *iridiumContext.FieldContext[T]](
		resolvers.SelectResolver,
		func(ctx *iridiumContext.FieldContext[T], i *SelectResolvable[T]) (*SelectConcrete, error) {
			return &SelectConcrete{
				BaseFormFieldConcrete: *bootstrap.MustResolveConcreteWithContext[*field.BaseFormFieldResolvable[T], *field.BaseFormFieldConcrete, *iridiumContext.FieldContext[T]](
					ctx, resolvers.BaseFormFieldResolver, &i.BaseFormFieldResolvable,
				),
				OptionsArr: i.OptionsArr.Get(ctx),
			}, nil
		},
	)
}
