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
		return attributes.LiveFieldAttributes(route, field.GetFormIdentifier(), field.DebounceMsInt, field.LiveOnBlurBool)
	})
}

func GenerateLiveToggleFieldAttributes[T core.Model](field *field.BaseFormFieldConcrete, ctx *ctxForm.Field[T]) (map[string]any, error) {
	return generateLiveRouteAttributes(field, ctx, func(route string) map[string]any {
		return attributes.LiveToggleFieldAttributes(route, field.GetFormIdentifier())
	})
}

func GenerateLiveButtonFieldAttributes[T core.Model](field *field.BaseFormFieldConcrete, ctx *ctxForm.Field[T]) (map[string]any, error) {
	return generateLiveRouteAttributes(field, ctx, func(route string) map[string]any {
		return attributes.LiveButtonAttributes(route, field.GetFormIdentifier())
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
		// across live field updates instead of reverting to the static FEID and
		// colliding with siblings. Mirrors the form template's self-sync echo;
		// uses the same precedence (query param, then host context override).
		if feid := liveFEID(ctx); feid != "" {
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

// liveFEID resolves the per-instance front-end id to echo on a live request
// URL. Precedence, highest first:
//
//  1. ctxkeys.FEIDResolved — the id the form resolver already resolved for THIS
//     render (via id.FEIDable.ResolveFEID) and stashed on the request context.
//     This is authoritative: it has already applied the grouping prefix to any
//     host override (e.g. "<prefix>-<blockID>"), so echoing it keeps the form's
//     DOM id stable through live updates instead of collapsing to a bare
//     override and dropping the prefix;
//  2. an already-echoed "feid" query param (keeps it stable across live
//     updates when no resolved value was stashed);
//  3. a host-supplied ctxkeys.FEIDOverride (the layout manager rendering one
//     form definition many times). Note this is the BARE override without the
//     prefix — a last resort; the stash in (1) is preferred precisely because
//     it preserves the prefix.
//
// Returns "" when none is present, in which case the live URL is left as-is and
// the form falls back to its static FEID.
func liveFEID[T core.Model](ctx *ctxForm.Field[T]) string {
	if ctx.Request == nil {
		return ""
	}
	if v, ok := ctx.Request.Context().Value(ctxkeys.FEIDResolved).(string); ok {
		if s := id.SanitizeFEID(v); s != "" {
			return s
		}
	}
	if q := id.SanitizeFEID(ctx.Request.URL.Query().Get("feid")); q != "" {
		return q
	}
	if v, ok := ctx.Request.Context().Value(ctxkeys.FEIDOverride).(string); ok {
		if s := id.SanitizeFEID(v); s != "" {
			return s
		}
	}
	return ""
}
