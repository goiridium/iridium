package i18n

import (
	stdcontext "context"
	"encoding/json"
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

	cache := clientCatalogJSONCache.Load()
	if cache == nil || cache.translator != translator {
		cache = &clientCatalogJSON{translator: translator}
		clientCatalogJSONCache.Store(cache)
	}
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
