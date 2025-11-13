package components

import (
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
				options, err = i.SearchResultsCallback(ctx, "")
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

	// Search Resolver. Output should be a JSON string
	//bootstrap.RegisterAction[*SelectResolvable[T], string, *iridiumContext.FieldContext[T]](
	//	resolvers.SelectSearchResolver,
	//	func(ctx *iridiumContext.FieldContext[T], i *SelectResolvable[T]) (string, error) {
	//		var options collections.IOrderedMap[string, string]
	//		var err error
	//		if i.SearchResultsCallback != nil {
	//			search := ctx.Request.URL.Query().Get("q")
	//			options, err = i.SearchResultsCallback(ctx, search)
	//			if err != nil {
	//				logger.Assert("You had an issue with your search results callback. Reverify")
	//				return "", err
	//			}
	//			logger.Warn(options.Json())
	//			return collections.JsonStrArray(options), nil
	//		} else {
	//			return "", fmt.Errorf("no search results callback provided")
	//		}
	//	},
	//)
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
