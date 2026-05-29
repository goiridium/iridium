package attributes

import (
	"errors"
	"maps"
	"net/url"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/attributes"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/context/ctxkeys"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/iridium/id"
	"github.com/iridiumgo/iridium/network/routes"
)

func GenerateLiveFieldAttributes[T core.Model](field *field.BaseFormFieldConcrete, ctx *ctxForm.Field[T]) (map[string]any, error) {
	return generateLiveRouteAttributes(field, ctx, func(route string) map[string]any {
		return attributes.LiveFieldAttributes(route, field.DebounceMsInt)
	})
}

func GenerateLiveToggleFieldAttributes[T core.Model](field *field.BaseFormFieldConcrete, ctx *ctxForm.Field[T]) (map[string]any, error) {
	return generateLiveRouteAttributes(field, ctx, func(route string) map[string]any {
		return attributes.LiveToggleFieldAttributes(route)
	})
}

func GenerateLiveButtonFieldAttributes[T core.Model](field *field.BaseFormFieldConcrete, ctx *ctxForm.Field[T]) (map[string]any, error) {
	return generateLiveRouteAttributes(field, ctx, func(route string) map[string]any {
		return attributes.LiveButtonAttributes(route)
	})
}

func generateLiveRouteAttributes[T core.Model](field *field.BaseFormFieldConcrete, ctx *ctxForm.Field[T], attrFn func(route string) map[string]any) (map[string]any, error) {
	att := field.AttributesMap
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
		liveURL := panelStr + route + routes.FormLiveRoute
		// Echo the form's per-instance feid on live requests so a form rendered
		// many times from one definition (e.g. the layout manager) keeps its id
		// across live field updates instead of reverting to the static FeId and
		// colliding with siblings. Mirrors the form template's self-sync echo;
		// uses the same precedence (query param, then host context override).
		if feid := liveFEId(ctx); feid != "" {
			liveURL += "?feid=" + url.QueryEscape(feid)
		}
		result := attrFn(liveURL)
		maps.Copy(result, att)
		return result, nil
	}
	// Always return a fresh copy - callers may mutate the result.
	result := make(map[string]any, len(att))
	maps.Copy(result, att)
	return result, nil
}

// liveFEId resolves the per-instance front-end id to echo on a live request
// URL. It mirrors the high-precedence portion of id.FEIdable.ResolveFEId: an
// already-echoed "feid" query param wins (keeps it stable across live updates),
// then a host-supplied context override (the layout manager rendering one form
// definition many times). Returns "" when neither is present, in which case the
// live URL is left as-is and the form falls back to its static FeId.
func liveFEId[T core.Model](ctx *ctxForm.Field[T]) string {
	if ctx.Request == nil {
		return ""
	}
	if q := id.SanitizeFEId(ctx.Request.URL.Query().Get("feid")); q != "" {
		return q
	}
	if v, ok := ctx.Request.Context().Value(ctxkeys.FEIdOverride).(string); ok {
		if s := id.SanitizeFEId(v); s != "" {
			return s
		}
	}
	return ""
}
