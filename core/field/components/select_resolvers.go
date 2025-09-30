package components

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/attributes"
	"github.com/iridiumgo/iridium/core/collections"
	iridiumContext "github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxkeys"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/util"
)

func RegisterSelectResolvers[T any]() {
	bootstrap.RegisterContextResolver[*SelectResolvable[T], *SelectConcrete, *iridiumContext.FieldContext[T]](
		resolvers.SelectResolver,
		func(ctx *iridiumContext.FieldContext[T], i *SelectResolvable[T]) (*SelectConcrete, error) {
			var options collections.IOrderedMap[string, string]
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

			sc := &SelectConcrete{
				BaseFormFieldConcrete: *bootstrap.MustResolveConcreteWithContext[*field.BaseFormFieldResolvable[T], *field.BaseFormFieldConcrete, *iridiumContext.FieldContext[T]](
					ctx, resolvers.BaseFormFieldResolver, &i.BaseFormFieldResolvable,
				),
				OptionsArr: options,
			}
			sc.AttributesMap = generateSectionAttributes(i, ctx)
			return sc, nil
		},
	)
}

func generateSectionAttributes[T any](bf *SelectResolvable[T], context *iridiumContext.FieldContext[T]) map[string]any {
	var att = map[string]any{}
	if bf.LiveBool.Get(context) == true {
		panel := context.Request.Context().Value(ctxkeys.PanelPath)
		if panel == nil {
			panel = ""
		}
		panelStr := panel.(string)
		if context.Request == nil {
			logger.Assert("Request is nil")
		}
		if bf.FormRouteFn == nil {
			logger.Assert("FormRouteFn is nil")
		}
		path, err := bf.FormRouteFn(context.Request)
		if err != nil {
			logger.Error("Error generating form route: %s", err.Error())
		}
		url := panelStr + path + "/form/live"

		att = util.MergeMaps(att, attributes.LiveSelectFieldAttributes(url, bf.DebounceStr.Get(context)))
	}
	return att
}
