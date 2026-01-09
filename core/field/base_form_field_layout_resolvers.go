package field

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxPage"
	"github.com/iridiumgo/iridium/core/field/fieldUtil"
	util2 "github.com/iridiumgo/iridium/core/util"
)

func RegisterBaseFormFieldLayoutResolvers[T core.Model]() {
	bootstrap.RegisterContextResolver[*BaseFormFieldLayoutResolvable[T], *BaseFormFieldLayoutConcrete, *ctxPage.Field[T]](
		resolvers.BaseFormFieldLayoutResolver,
		func(ctx *ctxPage.Field[T], brfl *BaseFormFieldLayoutResolvable[T]) (*BaseFormFieldLayoutConcrete, error) {
			var fields = make([]IFormField, 0)
			var fieldMap = make(map[string]IFormField)
			for _, field := range brfl.SchemaArr.Get(&ctx.FormSubmit) {
				cpy := field.Copy()

				ff := cpy.Resolve(ctx)
				fields = append(fields, ff)
				fieldMap[ff.GetName()] = ff
				if layout, ok := ff.(IFormLayout); ok {
					fieldMap = util2.MergeMaps(fieldMap, layout.GetFieldMap())
				}
			}

			// Limit column spans for fields to their grid's span maximum
			gridColumnMap := brfl.SchemaColumnsArr.Get(ctx)
			for _, field := range fields {
				fieldUtil.ConstrainColumnSpans(gridColumnMap, field)
			}

			return &BaseFormFieldLayoutConcrete{
				BaseFormFieldConcrete: *bootstrap.MustResolveConcreteWithContext[*BaseFormFieldResolvable[T], *BaseFormFieldConcrete, *ctxPage.Field[T]](
					ctx, resolvers.BaseFormFieldResolver, brfl.BaseFormFieldResolvable,
				),
				Fields:        fields,
				FieldsMap:     fieldMap,
				GridColumnMap: brfl.SchemaColumnsArr.Get(ctx),
			}, nil
		},
	)
}
