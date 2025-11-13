package components

import (
	"fmt"
	"net/http"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/attributes"
	"github.com/iridiumgo/iridium/core/collections"
	iridiumContext "github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxkeys"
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
				options, err = i.SearchResultsCallback(&iridiumContext.SelectSearchContext{
					Context: ctx.Context,
					Search:  "",
				})
				if err != nil {
					logger.Assert("You had an issue with your search results callback. Reverify")
					return nil, err
				}
			} else {
				options = i.OptionsArr.Get(ctx)
			}

			sc := &SelectConcrete{
				BaseFormFieldConcrete: i.BaseFormFieldResolvable.Resolve(ctx),
				SearchableBool:        i.SearchableBool.Get(ctx),
				ScrollableBool:        i.ScrollableBool.Get(ctx),
				MultipleBool:          i.MultipleBool.Get(ctx),
				PlaceholderStr:        i.PlaceholderStr.Get(ctx),
				NoResultsStr:          i.NoResultsStr.Get(ctx),
				NullableSingleBool:    i.NullableSingleBool.Get(ctx),

				OptionsArr:                options,
				GroupedOptionsArr:         i.GroupedOptionsArr.Get(ctx),
				NativeBool:                i.NativeBool.Get(ctx),
				RemoteSearchDebounceMsInt: i.RemoteSearchDebounceMsInt.Get(ctx),
				Type:                      i.typeConst,
				RemoteSearchUrl:           ctx.GetPanelPath() + i.ActionRouting.SlugStr,
				SearchesRemoteBool:        i.SearchesRemoteBool,
			}
			// If default value, then insert the default label
			if len(sc.ValueArr) > 0 {
				sc.DefaultLabelStr = sc.ValueArr[0]
				if i.OptionLabelFromValueCallback != nil {
					defaultLabel := i.OptionLabelFromValueCallback(ctx, sc.ValueArr[0])
					if defaultLabel != "" {
						sc.DefaultLabelStr = defaultLabel
					}
				}
			}

			sc.AttributesMap = generateSectionAttributes(i, ctx)
			return sc, nil
		},
	)

	// Search Resolver Context Factory
	bootstrap.RegisterActionContextFactoryAllRoutes[*SelectResolvable[T], *iridiumContext.FieldContext[T]](
		func(w http.ResponseWriter, r *http.Request, v *SelectResolvable[T]) (*iridiumContext.FieldContext[T], error) {
			// TODO - update to take the forms context
			return &iridiumContext.FieldContext[T]{
				FormSubmitContext: iridiumContext.FormSubmitContext[T]{
					Context: iridiumContext.NewContext(r, w),
				},
			}, nil
		},
	)

	// Register Remote Search Resolver. This does not have support for form context right now. We could add that in the future.
	bootstrap.RegisterActionContextFactoryAllRoutes[*SelectResolvable[T], *iridiumContext.SelectSearchContext](
		func(w http.ResponseWriter, r *http.Request, v *SelectResolvable[T]) (*iridiumContext.SelectSearchContext, error) {
			search := r.URL.Query().Get("q")
			return &iridiumContext.SelectSearchContext{
				Context: iridiumContext.NewContext(r, w),
				Search:  search,
			}, nil
		},
	)
	bootstrap.RegisterContextResolver[*SelectResolvable[T], collections.IOrderedMap[string, string], *iridiumContext.SelectSearchContext](
		resolvers.SelectSearchResolver, func(ctx *iridiumContext.SelectSearchContext, v *SelectResolvable[T]) (collections.IOrderedMap[string, string], error) {
			if v.SearchResultsCallback != nil {
				options, err := v.SearchResultsCallback(ctx)
				if err != nil {
					logger.Assert("You had an issue with your search results callback. Reverify")
					return nil, err
				}
				var result collections.IOrderedMap[string, string] = options
				return result, nil
			} else {
				return nil, fmt.Errorf("no search results callback provided")
			}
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
