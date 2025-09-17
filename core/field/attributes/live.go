package attributes

import (
	"github.com/asosick/iridium/core/attributes"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/context/ctxkeys"
	"github.com/asosick/iridium/core/field"
	"github.com/asosick/iridium/core/logger"
	"github.com/asosick/iridium/core/util"
)

func GenerateLiveFieldAttributes[T any](field *field.BaseFormFieldResolvable[T], ctx *context.FieldContext[T]) map[string]any {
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
		if field.FormRouteFn == nil {
			logger.Assert("FormRouteFn is nil")
		}
		path, err := field.FormRouteFn(ctx.Request)
		if err != nil {
			logger.Error("Error generating form route: %s", err.Error())
		}
		url := panelStr + path + "/form/live"

		att = util.MergeMaps(att, attributes.LiveFieldAttributes(url, field.DebounceStr.Get(ctx)))
	}
	return att
}

func GenerateLiveToggleFieldAttributes[T any](field *field.BaseFormFieldResolvable[T], ctx *context.FieldContext[T]) map[string]any {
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
		if field.FormRouteFn == nil {
			logger.Assert("FormRouteFn is nil")
		}
		path, err := field.FormRouteFn(ctx.Request)
		if err != nil {
			logger.Error("Error generating form route: %s", err.Error())
		}
		url := panelStr + path + "/form/live"

		att = util.MergeMaps(att, attributes.LiveToggleFieldAttributes(url))
	}
	return att
}
