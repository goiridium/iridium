package i18n

import (
	stdcontext "context"
	"encoding/json"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
)

// clientCatalogJSON holds the encoded client catalogue of each locale for one
// translator. A catalogue is fixed once its translator is set (SetTranslator),
// so the encoding is too; another translator starts another cache.
type clientCatalogJSON struct {
	translator *Translator
	byLocale   sync.Map // locale -> string
	locales    atomic.Int32
	// supported is the translator's locales, space-separated (ClientLocales).
	supported string
}

// clientCatalogJSONLocales bounds the cache: a locale comes from the request,
// and the cache must not grow with whatever a client sends.
const clientCatalogJSONLocales = 128

var clientCatalogJSONCache atomic.Pointer[clientCatalogJSON]

// ClientCatalogJSON returns ClientCatalog encoded as a JSON object, the form
// every page carries to the browser. Building and encoding the catalogue was
// done for each page; it is done once per locale for the application's
// translator.
func ClientCatalogJSON(contexts ...stdcontext.Context) string {
	translator := currentTranslator()
	if translator == nil {
		return "{}"
	}
	ctx := stdcontext.Context(nil)
	if len(contexts) > 0 {
		ctx = contexts[0]
	}
	locale := translator.Locale
	if ctx != nil {
		locale = Locale(ctx)
	}

	cache := clientCatalogCache(translator)
	if encoded, ok := cache.byLocale.Load(locale); ok {
		return encoded.(string)
	}
	encoded, err := json.Marshal(ClientCatalog(contexts...))
	if err != nil {
		return "{}"
	}
	if cache.locales.Add(1) <= clientCatalogJSONLocales {
		cache.byLocale.Store(locale, string(encoded))
	}
	return string(encoded)
}

// clientCatalogCache returns the cache of translator, starting a new one when
// the application's translator changed.
func clientCatalogCache(translator *Translator) *clientCatalogJSON {
	cache := clientCatalogJSONCache.Load()
	if cache == nil || cache.translator != translator {
		cache = &clientCatalogJSON{translator: translator, supported: strings.Join(catalogLocales(translator.Catalog), " ")}
		clientCatalogJSONCache.Store(cache)
	}
	return cache
}

// ClientLocales returns the locales a request can use, space-separated, for
// the browser: those of the application's catalogue, with pt-br and zh-tw
// when it has pt and zh. A language switcher in the browser keeps a locale
// from this list, so a language an app adds with SetTranslator can be chosen
// there too.
func ClientLocales() string {
	translator := currentTranslator()
	if translator == nil {
		return ""
	}
	return clientCatalogCache(translator).supported
}

func catalogLocales(catalog Catalog) []string {
	locales := make([]string, 0, len(catalog)+2)
	for locale := range catalog {
		// A request's locale is lower case with hyphens, so a catalogue entry
		// spelled otherwise can never be chosen.
		if locale != "" && locale == strings.ToLower(strings.ReplaceAll(strings.TrimSpace(locale), "_", "-")) {
			locales = append(locales, locale)
		}
	}
	for _, regional := range []string{"pt-br", "zh-tw"} {
		if _, ok := catalog[regional]; ok {
			continue
		}
		base, _, _ := strings.Cut(regional, "-")
		if _, ok := catalog[base]; ok {
			locales = append(locales, regional)
		}
	}
	sort.Strings(locales)
	return locales
}
