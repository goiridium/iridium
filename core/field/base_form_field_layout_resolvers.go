package field

import (
	"net/http"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/resolvers"
	iridiumContext "github.com/asosick/iridium/core/context"
)

func RegisterBaseFormFieldLayoutResolvers[T any]() {
	type ty = BaseFormFieldLayoutResolvable[*iridiumContext.FieldContext[T]]
	type ctxT = *iridiumContext.FieldContext[T]

	bootstrap.RegisterNamedResolver[ty](
		resolvers.BaseFormFieldLayoutResolver,
		func(w http.ResponseWriter, r *http.Request, brfl ty) (bootstrap.Resolvable, error) {
			return bootstrap.ResolvableFunc(
				func(w http.ResponseWriter, r *http.Request) (any, error) {
					ctx := &iridiumContext.FieldContext[T]{Context: iridiumContext.NewContext(r, w)}
					var fields = make([]IFormField, 0)
					for _, field := range brfl.Fields {
						cpy := field.Copy()
						cpy.ISetPrefixKey(brfl.Name)

						ff := cpy.Resolve(ctx)
						fields = append(fields, ff)
					}
					return BaseFormFieldLayoutConcrete{
						BaseFormFieldConcrete: bootstrap.ResolveToConcreteSafe[BaseFormFieldResolvable[*iridiumContext.FieldContext[T]], BaseFormFieldConcrete](
							w, r, resolvers.BaseFormFieldResolver, brfl.BaseFormFieldResolvable,
						),
						Fields:  fields,
						Columns: brfl.Columns.Get(ctx),
					}, nil
				},
			), nil
		},
	)
}
