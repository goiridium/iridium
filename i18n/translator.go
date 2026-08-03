package i18n

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/iridiumgo/iridium/i18n/translations"
)

type Catalog map[string]map[string]string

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

func T(key string, args ...any) string {
	if GlobalTranslator == nil {
		return key
	}
	if msg, ok := lookup(GlobalTranslator.Catalog, GlobalTranslator.Locale, key); ok {
		return format(msg, args...)
	}

	if GlobalTranslator.FallbackLocal != "" && GlobalTranslator.FallbackLocal != GlobalTranslator.Locale {
		if msg, ok := lookup(GlobalTranslator.Catalog, GlobalTranslator.FallbackLocal, key); ok {
			return format(msg, args...)
		}
	}

	return key
}

// Error writes a translated plain-text response for endpoints that are not
// rendered through the normal error-page middleware.
func Error(w http.ResponseWriter, key string, status int, args ...any) {
	http.Error(w, T(key, args...), status)
}

// ClientCatalog returns the user-interface strings needed by the browser.
// Keeping this separate from validation and server-only messages avoids
// embedding the full catalogue in every page.
func ClientCatalog() map[string]string {
	result := make(map[string]string)
	if GlobalTranslator == nil {
		return result
	}
	copyClientMessages(result, localeCatalog(GlobalTranslator.Catalog, GlobalTranslator.FallbackLocal))
	copyClientMessages(result, localeCatalog(GlobalTranslator.Catalog, GlobalTranslator.Locale))
	return result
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
		case "ar", "fa", "he", "ps", "ur", "dv", "ku":
			return "rtl"
		}
	}
	return "ltr"
}
