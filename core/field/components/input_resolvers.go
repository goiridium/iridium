package components

import (
	"net/http"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/resolvers"
	iridiumContext "github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/field"
)

func registerInput[T any]() {

	type ty = InputResolvable[*iridiumContext.FieldContext[T]]

	bootstrap.RegisterNamedResolver[ty](
		resolvers.BaseFormFieldResolver,
		func(w http.ResponseWriter, r *http.Request, i ty) (bootstrap.Resolvable, error) {
			return bootstrap.ResolvableFunc(
				func(w http.ResponseWriter, r *http.Request) (any, error) {
					ctx := &iridiumContext.FieldContext[T]{}
					return &InputConcrete{
						BaseFormFieldConcrete: bootstrap.ResolveToConcreteSafe[field.BaseFormFieldResolvable[*iridiumContext.FieldContext[T]], field.BaseFormFieldConcrete](
							w, r, resolvers.BaseFormFieldResolver, i.BaseFormFieldResolvable,
						),
						TextStr:        i.TextStr.Get(ctx),
						ActionFn:       i.ActionFn.Get(ctx),
						DescriptionStr: i.DescriptionStr.Get(ctx),
						InlineBool:     i.InlineBool.Get(ctx),
						SuffixIconObj:  i.SuffixIconObj.Get(ctx),
						PrefixIconObj:  i.PrefixIconObj.Get(ctx),
					}, nil
				},
			), nil
		},
	)

}
