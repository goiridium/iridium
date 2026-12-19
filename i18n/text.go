package i18n

import (
	stdcontext "context"

	"github.com/goiridium/iridium/config"
)

// AutoText is StaticText when the config of the app ctx belongs to has
// TranslateText on, and s unchanged otherwise. Resolvables call it for every
// static string they return.
func AutoText(ctx any, s string) (string, bool) {
	requestContext := safeRequestContext(ctx)
	if !config.From(requestContext).TranslateText {
		return s, false
	}
	return staticText(requestContext, s)
}

// Text returns s, a piece of the application's interface text, in the locale
// of ctx (a context.Context, *http.Request or Iridium context), or s itself
// when the locale's catalogue has no entry for it. An application translates
// its own text by using that text as the key in its catalogue
// (SetTranslator), so the default language needs no entries:
//
//	fr := maps.Clone(translations.Fr)
//	fr["Save changes"] = "Enregistrer les modifications"
//
// With config.TranslateText on, Iridium does this for every static string an
// application passes to its builders (labels, titles, descriptions, tooltips,
// ...); callbacks such as LabelFn call Text themselves. Text works whether or
// not the setting is on.
func Text(ctx any, s string) string {
	translated, _ := StaticText(ctx, s)
	return translated
}

// StaticText is Text, and reports whether s was translated. It looks in the
// request locale's catalogue, then the fallback locale's, so text written as a
// key ("events.upcoming") with an entry in each locale shows the fallback's
// where the locale lacks one.
func StaticText(ctx any, s string) (string, bool) {
	return staticText(safeRequestContext(ctx), s)
}

func staticText(ctx stdcontext.Context, s string) (string, bool) {
	if s == "" {
		return s, false
	}
	translator := currentTranslator()
	if translator == nil {
		return s, false
	}
	// The reader's locale, then its language (a regional entry may hold only
	// what differs), then the fallback.
	candidates := append(localeCandidates(Locale(ctx)), localeCandidates(translator.FallbackLocal)...)
	for _, candidate := range candidates {
		if translated, ok := translator.Catalog[candidate][s]; ok && translated != "" {
			return translated, translated != s
		}
	}
	return s, false
}

// safeRequestContext is requestContext for contexts that may be typed nil
// pointers, whose GetRequest would panic.
func safeRequestContext(value any) (ctx stdcontext.Context) {
	defer func() {
		if recover() != nil {
			ctx = nil
		}
	}()
	return requestContext(value)
}
