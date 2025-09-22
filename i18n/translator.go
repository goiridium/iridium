package i18n

import (
	"fmt"
)

type Catalog map[string]map[string]string

// Translator is immutable, safe for concurrent use.
type Translator struct {
	locale        string
	defaultLocale string
	catalog       Catalog
}

// NewTranslator creates an immutable translator with a fixed locale.
func NewTranslator(locale, defaultLocale string, catalog Catalog) *Translator {
	return &Translator{
		locale:        locale,
		defaultLocale: defaultLocale,
		catalog:       catalog,
	}
}

func (t *Translator) Translate(key string, args ...interface{}) string {
	if t == nil {
		if len(args) == 0 {
			return key
		}
		return fmt.Sprintf(key, args...)
	}
	// try locale
	if msg, ok := lookup(t.catalog, t.locale, key); ok {
		if len(args) == 0 {
			return msg
		}
		return fmt.Sprintf(msg, args...)
	}
	// fallback to default
	if t.defaultLocale != "" && t.defaultLocale != t.locale {
		if msg, ok := lookup(t.catalog, t.defaultLocale, key); ok {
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
