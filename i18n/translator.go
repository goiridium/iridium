package i18n

import (
	"fmt"

	"github.com/iridiumgo/iridium/i18n/translations"
)

type Catalog map[string]map[string]string

var defaultCatalog = Catalog{
	"en": translations.En,
	"fr": translations.Fr,
}

var GlobalTranslator = NewTranslator("", "en", defaultCatalog)

type Translator struct {
	Locale        string
	FallbackLocal string
	Catalog       Catalog
}

// NewTranslator creates an immutable translator with a fixed Locale.
func NewTranslator(locale, defaultLocale string, catalog Catalog) *Translator {
	return &Translator{
		Locale:        locale,
		FallbackLocal: defaultLocale,
		Catalog:       catalog,
	}
}

// SetTranslator sets the global translator
func SetTranslator(t *Translator) {
	GlobalTranslator = t
}

func SetLocale(locale string) {
	GlobalTranslator.Locale = locale
}

func T(key string, args ...interface{}) string {
	if GlobalTranslator == nil {
		if len(args) == 0 {
			return key
		}
		return fmt.Sprintf(key, args...)
	}
	// try Locale
	if msg, ok := lookup(GlobalTranslator.Catalog, GlobalTranslator.Locale, key); ok {
		if len(args) == 0 {
			return msg
		}
		return fmt.Sprintf(msg, args...)
	}
	// fallback to default
	if GlobalTranslator.FallbackLocal != "" && GlobalTranslator.FallbackLocal != GlobalTranslator.Locale {
		if msg, ok := lookup(GlobalTranslator.Catalog, GlobalTranslator.FallbackLocal, key); ok {
			if len(args) == 0 {
				return msg
			}
			return fmt.Sprintf(msg, args...)
		}
	}
	// missing key -> return key (formatted if args provided)
	if len(args) == 0 {
		return key
	}
	return fmt.Sprintf(key, args...)
}

func lookup(cat Catalog, locale, key string) (string, bool) {
	if cat == nil {
		return "", false
	}
	lmap, ok := cat[locale]
	if !ok {
		return "", false
	}
	msg, ok := lmap[key]
	return msg, ok
}
