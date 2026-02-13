package field

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxPage"
)

func RegisterBaseFormFieldLayoutResolvers[T core.Model]() {
	bootstrap.RegisterContextResolver[*BaseFormFieldLayoutResolvable[T], *BaseFormFieldLayoutConcrete, *ctxPage.Field[T]](
		resolvers.BaseFormFieldLayoutResolver,
		func(ctx *ctxPage.Field[T], brfl *BaseFormFieldLayoutResolvable[T]) (*BaseFormFieldLayoutConcrete, error) {
			// Limit column spans for fields to their grid's span maximum- TODO probably needs to be moved..?
			//gridColumnMap := brfl.SchemaColumnsArr.get(ctx)
			//for _, field := range fields {
			//	fieldUtil.ConstrainColumnSpans(gridColumnMap, field)
			//}

			var fields []IFormField
			for _, f := range brfl.GetFields(&ctx.FormSubmit) {
				fields = append(fields, f.Resolve(ctx))
			}

			// The resolved subfields in the Field and FieldMap variables are set elsewhere.
			// We can't resolve them in here because each individual fields needs to create its own context.
			// If we tried to resolve them here, then we'd end up only able to use the ctx for the layout
			// to resolve sub fields, which breaks a lot of functionality.
			// So we insert the final resolved fields inside the lifecycle.go resolution method. Not ideal, but its the way it is.
			return &BaseFormFieldLayoutConcrete{
				BaseFormFieldConcrete: *bootstrap.MustResolveConcreteWithContext[*BaseFormFieldResolvable[T], *BaseFormFieldConcrete, *ctxPage.Field[T]](
					ctx, resolvers.BaseFormFieldResolver, brfl.BaseFormFieldResolvable,
				),
				GridColumnMap: brfl.SchemaColumnsArr.Get(ctx),
				Fields:        fields,
			}, nil
		},
	)
}
