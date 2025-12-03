package attributes

import (
	"errors"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/attributes"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxkeys"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/util"
	"github.com/iridiumgo/iridium/network/routes"
)

func GenerateLiveFieldAttributes[T core.Model](field *field.BaseFormFieldConcrete, ctx *context.FieldContext[T]) (map[string]any, error) {
	var att = field.AttributesMap
	if field.CLive == true {
		panelStr := ctx.GetPanelPath()
		if ctx.Request == nil {
			return nil, errors.New("request is nil when attempting to generate live field attributes")
		}

		// get the form's slug
		route, err := field.SlugResolver(ctx.Request)
		if err != nil {
			return nil, err
		}

		url := panelStr + route + routes.FormLiveRoute

		att = util.MergeMaps(att, attributes.LiveFieldAttributes(url, field.CDebounce))
	}
	return att, nil
}

func GenerateLiveToggleFieldAttributes[T core.Model](field *field.BaseFormFieldResolvable[T], ctx *context.FieldContext[T]) map[string]any {
	var att = map[string]any{}
	if field.LiveBool.Get(ctx) == true {
		panel := ctx.Request.Context().Value(ctxkeys.PanelPath)
		if panel == nil {
			panel = ""
		}
		panelStr := panel.(string)
		if ctx.Request == nil {
			logger.Assert("Request is nil")
		}
		if field.SlugResolver == nil {
			logger.Assert("SlugResolver is nil")
		}
		path, err := field.SlugResolver(ctx.Request)
		if err != nil {
			logger.Error("Error generating form route: %s", err.Error())
		}
		url := panelStr + path + "/form/live"

		att = util.MergeMaps(att, attributes.LiveToggleFieldAttributes(url))
	}
	return att
}
