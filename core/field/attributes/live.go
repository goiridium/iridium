package attributes

import (
	"errors"
	"maps"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/attributes"
	"github.com/iridiumgo/iridium/core/context/ctxPage"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/network/routes"
)

func GenerateLiveFieldAttributes[T core.Model](field *field.BaseFormFieldConcrete, ctx *ctxPage.Field[T]) (map[string]any, error) {
	return generateLiveRouteAttributes(field, ctx, func(route string) map[string]any {
		return attributes.LiveFieldAttributes(route, field.DebounceMsInt)
	})
}

func GenerateLiveToggleFieldAttributes[T core.Model](field *field.BaseFormFieldConcrete, ctx *ctxPage.Field[T]) (map[string]any, error) {
	return generateLiveRouteAttributes(field, ctx, func(route string) map[string]any {
		return attributes.LiveToggleFieldAttributes(route)
	})
}

func GenerateLiveButtonFieldAttributes[T core.Model](field *field.BaseFormFieldConcrete, ctx *ctxPage.Field[T]) (map[string]any, error) {
	return generateLiveRouteAttributes(field, ctx, func(route string) map[string]any {
		return attributes.LiveButtonAttributes(route)
	})
}

func generateLiveRouteAttributes[T core.Model](field *field.BaseFormFieldConcrete, ctx *ctxPage.Field[T], attrFn func(route string) map[string]any) (map[string]any, error) {
	var att = field.AttributesMap
	if field.LiveBool == true {
		panelStr := ctx.GetPanelPath()
		if ctx.Request == nil {
			return nil, errors.New("request is nil when attempting to generate live field attributes")
		}

		// get the form's slug
		route, err := field.SlugResolver(ctx)
		if err != nil {
			return nil, err
		}
		url := panelStr + route + routes.FormLiveRoute
		var result map[string]any
		result = attrFn(url)
		maps.Copy(result, att)
		return result, nil
	}
	return att, nil
}
