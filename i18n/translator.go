package i18n

import (
	stdcontext "context"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strings"
	"sync"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/i18n/translations"
)

type Catalog map[string]map[string]string

const LocaleCookieName = "iridium-locale"

var defaultCatalog = Catalog{
	"en": translations.En,
	"fr": translations.Fr,
	"es": translations.Es,
	"de": translations.De,
	"pt": translations.Pt,
	"ja": translations.Ja,
	"ko": translations.Ko,
	"zh": translations.Zh,
	"ar": translations.Ar,
}

var GlobalTranslator = NewTranslator("en", "en", defaultCatalog)

var translatorMu sync.RWMutex

// Translator translates keys in Locale, and in FallbackLocal for a key
// Locale's catalogue lacks. The application's translator (SetTranslator)
// gives requests its catalogue and fallback; its Locale is the default of an
// app whose AppLocale the catalogue lacks.
type Translator struct {
	Locale        string
	FallbackLocal string
	Catalog       Catalog
}

// NewTranslator creates an immutable translator with a fixed Locale and the
// locale to fall back to for a key the locale lacks.
func NewTranslator(locale, fallbackLocale string, catalog Catalog) *Translator {
	return &Translator{
		Locale:        locale,
		FallbackLocal: fallbackLocale,
		Catalog:       catalog,
	}
}

// SetTranslator sets the application translator. Configure this during
// application startup; request-specific locales belong in request context.
// Its catalogue replaces the built-in one, and its locales are the ones
// requests can use: to add a locale or keys, build the catalogue from the
// maps in i18n/translations (copy a map before changing it). The catalogue is
// the process's, shared by its apps; an app's default locale is its config's
// AppLocale. A catalogue's locales are read without regard to case, with _
// read as -, as language tags are: an entry under "fr-CA" serves fr-CA.
func SetTranslator(t *Translator) {
	t = withRequestLocales(t)
	translatorMu.Lock()
	defer translatorMu.Unlock()
	GlobalTranslator = t
}

// withRequestLocales returns t, or a copy whose catalogue names its locales
// as requests do (lower case, with -), so that an entry under "fr-CA" or
// "fr_CA" can be chosen. An entry already named that way wins over one that
// isn't. The message maps are shared, not copied.
func withRequestLocales(t *Translator) *Translator {
	if t == nil {
		return nil
	}
	renamed := false
	for locale := range t.Catalog {
		if requestLocale(locale) != locale {
			renamed = true
			break
		}
	}
	if !renamed {
		return t
	}
	catalog := make(Catalog, len(t.Catalog))
	for _, locale := range slices.Sorted(maps.Keys(t.Catalog)) {
		name := requestLocale(locale)
		if _, taken := catalog[name]; taken && name != locale {
			continue
		}
		catalog[name] = t.Catalog[locale]
	}
	copied := *t
	copied.Catalog = catalog
	return &copied
}

// requestLocale spells a locale as a request's is: lower case, with -.
func requestLocale(locale string) string {
	return strings.ToLower(strings.TrimSpace(strings.ReplaceAll(locale, "_", "-")))
}

// activeCatalog returns the current translator's catalogue, or the built-in
// one when there is none.
func activeCatalog() Catalog {
	if translator := currentTranslator(); translator != nil && translator.Catalog != nil {
		return translator.Catalog
	}
	return defaultCatalog
}

// T translates a key in the locale of the context passed first:
//
//	T(ctx, "ui.actions.save")
//
// The context may be a standard context.Context, *http.Request, or an Iridium
// context exposing GetRequest(); its locale is the request's, else its app's
// default (DefaultLocale). Code outside a request passes the app's Context.
// Without a context, T translates in the default config's locale:
//
//	T("ui.actions.save")
func T(value any, args ...any) string {
	ctx, key, messageArgs, ok := translationArguments(value, args)
	if !ok {
		return ""
	}
	return translate(ctx, key, messageArgs...)
}

// Error writes a translated plain-text response for endpoints that are not
// rendered through the normal error-page middleware.
// It accepts either Error(w, key, status, args...) or
// Error(ctx, w, key, status, args...).
func Error(value any, args ...any) {
	ctx := stdcontext.Context(nil)
	var w http.ResponseWriter
	var key string
	var status int

	if requestCtx := requestContext(value); requestCtx != nil {
		ctx = requestCtx
		if len(args) < 3 {
			return
		}
		w, _ = args[0].(http.ResponseWriter)
		key, _ = args[1].(string)
		status, _ = args[2].(int)
		args = args[3:]
	} else {
		w, _ = value.(http.ResponseWriter)
		if len(args) < 2 {
			return
		}
		key, _ = args[0].(string)
		status, _ = args[1].(int)
		args = args[2:]
	}

	if w == nil || key == "" {
		return
	}
	http.Error(w, translate(ctx, key, args...), status)
}

// ClientCatalog returns the user-interface strings needed by the browser.
// Keeping this separate from validation and server-only messages avoids
// embedding the full catalogue in every page.
func ClientCatalog(contexts ...stdcontext.Context) map[string]string {
	result := make(map[string]string)
	if currentTranslator() == nil {
		return result
	}

	ctx := stdcontext.Context(nil)
	if len(contexts) > 0 {
		ctx = contexts[0]
	}
	translator := translatorFor(ctx)
	copyClientMessages(result, localeCatalog(translator.Catalog, translator.FallbackLocal))
	// A regional entry may hold only what differs from its language's: the
	// language's messages go first, and the regional ones over them.
	for _, candidate := range slices.Backward(localeCandidates(translator.Locale)) {
		copyClientMessages(result, translator.Catalog[candidate])
	}
	return result
}

// Locale returns the normalized request locale, or the default locale of the
// app ctx belongs to (DefaultLocale) when the request has not passed through
// Lang middleware.
func Locale(ctx stdcontext.Context) string {
	if ctx != nil {
		if locale, ok := ctx.Value(ctxkeys.Locale).(string); ok {
			if normalized := NormalizeLocale(locale); normalized != "" {
				return normalized
			}
		}
	}
	return DefaultLocale(ctx)
}

// DefaultLocale returns the default locale of the app ctx belongs to: its
// config's AppLocale, or the translator's Locale when the catalogue lacks it.
// A context that belongs to no app has the default config's.
func DefaultLocale(ctx stdcontext.Context) string {
	fallback := "en"
	if translator := currentTranslator(); translator != nil {
		fallback = ResolveLocale(translator.Locale, "en")
	}
	return ResolveLocale(config.From(ctx).AppLocale, fallback)
}

// ResolveLocale returns the first supported locale, falling back to the
// configured fallback and finally English. Regional tags use their base
// language unless a supported regional catalogue exists.
func ResolveLocale(preferred, fallback string) string {
	if normalized := NormalizeLocale(preferred); normalized != "" {
		return normalized
	}
	if normalized := NormalizeLocale(fallback); normalized != "" {
		return normalized
	}
	return "en"
}

// NormalizeLocale validates and canonicalizes a user-provided locale before it
// is stored in request context or used to select client assets.
func NormalizeLocale(locale string) string {
	normalized := strings.ToLower(strings.TrimSpace(strings.ReplaceAll(locale, "_", "-")))
	if normalized == "" {
		return ""
	}
	if supportedLocale(normalized) {
		return normalized
	}
	if separator := strings.IndexByte(normalized, '-'); separator > 0 {
		base := normalized[:separator]
		if supportedLocale(base) {
			return base
		}
	}
	return ""
}

// supportedLocale reports whether the active catalogue has locale.
// Brazilian Portuguese and traditional Chinese are kept as requested (the
// browser loads regional upload and date picker strings for them) and
// translated from pt and zh when the catalogue has no regional entry.
func supportedLocale(locale string) bool {
	catalog := activeCatalog()
	if _, ok := catalog[locale]; ok {
		return true
	}
	if base, _, regional := strings.Cut(locale, "-"); regional && (locale == "pt-br" || locale == "zh-tw") {
		_, ok := catalog[base]
		return ok
	}
	return false
}

func translate(ctx stdcontext.Context, key string, args ...any) string {
	translator := translatorFor(ctx)
	if msg, ok := lookup(translator.Catalog, translator.Locale, key); ok {
		return format(msg, args...)
	}

	if translator.FallbackLocal != "" && translator.FallbackLocal != translator.Locale {
		if msg, ok := lookup(translator.Catalog, translator.FallbackLocal, key); ok {
			return format(msg, args...)
		}
	}

	return key
}

func translatorFor(ctx stdcontext.Context) *Translator {
	translator := currentTranslator()
	if translator == nil {
		return NewTranslator("en", "en", defaultCatalog)
	}
	return NewTranslator(Locale(ctx), translator.FallbackLocal, translator.Catalog)
}

func currentTranslator() *Translator {
	translatorMu.RLock()
	defer translatorMu.RUnlock()
	return GlobalTranslator
}

func translationArguments(value any, args []any) (stdcontext.Context, string, []any, bool) {
	if ctx := requestContext(value); ctx != nil {
		if len(args) == 0 {
			return nil, "", nil, false
		}
		key, ok := args[0].(string)
		if !ok {
			return nil, "", nil, false
		}
		return ctx, key, args[1:], true
	}

	key, ok := value.(string)
	if ok {
		return nil, key, args, true
	}
	if len(args) > 0 {
		key, ok := args[0].(string)
		if ok {
			return nil, key, args[1:], true
		}
	}
	return nil, "", nil, false
}

func requestContext(value any) stdcontext.Context {
	switch value := value.(type) {
	// An Iridium context is read through its request, as ctxbase.RequestContext
	// does: the request carries the app's config and locale, whatever context
	// the value may also embed.
	case interface{ GetRequest() *http.Request }:
		request := value.GetRequest()
		if request == nil {
			return nil
		}
		return request.Context()
	case stdcontext.Context:
		return value
	case *http.Request:
		if value == nil {
			return nil
		}
		return value.Context()
	default:
		return nil
	}
}

func copyClientMessages(target, source map[string]string) {
	for key, value := range source {
		if strings.HasPrefix(key, "ui.") {
			target[key] = value
		}
	}
}

func format(message string, args ...any) string {
	if len(args) == 0 {
		return message
	}
	if strings.Contains(message, "{0}") {
		for index, arg := range args {
			message = strings.ReplaceAll(message, fmt.Sprintf("{%d}", index), fmt.Sprint(arg))
		}
		return message
	}
	return fmt.Sprintf(message, args...)
}

func lookup(cat Catalog, locale, key string) (string, bool) {
	if cat == nil {
		return "", false
	}
	for _, candidate := range localeCandidates(locale) {
		lmap, ok := cat[candidate]
		if !ok {
			continue
		}
		msg, ok := lmap[key]
		if ok {
			return msg, true
		}
	}
	return "", false
}

func localeCatalog(cat Catalog, locale string) map[string]string {
	for _, candidate := range localeCandidates(locale) {
		if messages, ok := cat[candidate]; ok {
			return messages
		}
	}
	return nil
}

func localeCandidates(locale string) []string {
	normalized := strings.ToLower(strings.TrimSpace(strings.ReplaceAll(locale, "_", "-")))
	if normalized == "" {
		return nil
	}
	if separator := strings.IndexByte(normalized, '-'); separator > 0 {
		return []string{normalized, normalized[:separator]}
	}
	return []string{normalized}
}

// Direction returns the document direction for locales whose scripts flow
// right-to-left. Keeping this in the framework lets applications use regional
// tags such as ar-SA without duplicating locale parsing in their templates.
func Direction(locale string) string {
	for _, candidate := range localeCandidates(locale) {
		switch candidate {
		case "ar", "ckb", "fa", "he", "ps", "ur", "dv", "ku":
			return "rtl"
		}
	}
	return "ltr"
}
