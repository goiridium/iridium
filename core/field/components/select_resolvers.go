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
			options := map[string]string{}
			var err error
			if i.SearchResultsCallback != nil {
				search := ctx.Request.URL.Query().Get("search")
				options, err = i.SearchResultsCallback(ctx, search)
				if err != nil {
					panic("You had an issue with your search results callback. Reverify")
					return nil, err
				}
			} else {
				options = i.OptionsArr.Get(ctx)
			}

			return &SelectConcrete{
				BaseFormFieldConcrete: *bootstrap.MustResolveConcreteWithContext[*field.BaseFormFieldResolvable[T], *field.BaseFormFieldConcrete, *iridiumContext.FieldContext[T]](
					ctx, resolvers.BaseFormFieldResolver, &i.BaseFormFieldResolvable,
				),
				OptionsArr: options,
			}, nil
		},
	)
}
