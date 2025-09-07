package field

import (
	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/resolvers"
	iridiumContext "github.com/asosick/iridium/core/context"
)

func RegisterBaseFormFieldLayoutResolvers[T any]() {
	bootstrap.RegisterNamedResolverWithContext[*BaseFormFieldLayoutResolvable[T], *iridiumContext.FieldContext[T]](
		resolvers.BaseFormFieldLayoutResolver,
		func(ctx *iridiumContext.FieldContext[T], brfl *BaseFormFieldLayoutResolvable[T]) (bootstrap.Resolvable, error) {
			var fields = make([]IFormField, 0)
			for _, field := range brfl.Fields {
				cpy := field.Copy()
				cpy.ISetPrefixKey(brfl.Name)

				ff := cpy.Resolve(ctx)
				fields = append(fields, ff)
			}
			return &BaseFormFieldLayoutConcrete{
				BaseFormFieldConcrete: bootstrap.ResolveNamedResolverWithContext[BaseFormFieldResolvable[T], BaseFormFieldConcrete, *iridiumContext.FieldContext[T]](
					ctx, resolvers.BaseFormFieldResolver, brfl.BaseFormFieldResolvable,
				),
				Fields:  fields,
				Columns: brfl.Columns.Get(ctx),
			}, nil
		},
	)
}
