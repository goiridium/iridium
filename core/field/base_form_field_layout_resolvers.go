package field

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	iridiumContext "github.com/iridiumgo/iridium/core/context"
)

func RegisterBaseFormFieldLayoutResolvers[T any]() {
	bootstrap.RegisterContextResolver[*BaseFormFieldLayoutResolvable[T], *BaseFormFieldLayoutConcrete, *iridiumContext.FieldContext[T]](
		resolvers.BaseFormFieldLayoutResolver,
		func(ctx *iridiumContext.FieldContext[T], brfl *BaseFormFieldLayoutResolvable[T]) (*BaseFormFieldLayoutConcrete, error) {
			var fields = make([]IFormField, 0)
			for _, field := range brfl.SchemaArr {
				cpy := field.Copy()
				cpy.ISetPrefixKey(brfl.Name)

				ff := cpy.Resolve(ctx)
				fields = append(fields, ff)
			}
			return &BaseFormFieldLayoutConcrete{
				BaseFormFieldConcrete: *bootstrap.MustResolveConcreteWithContext[*BaseFormFieldResolvable[T], *BaseFormFieldConcrete, *iridiumContext.FieldContext[T]](
					ctx, resolvers.BaseFormFieldResolver, &brfl.BaseFormFieldResolvable,
				),
				Fields:        fields,
				GridColumnMap: brfl.SchemaColumnsArr.Get(ctx),
			}, nil
		},
	)
}
