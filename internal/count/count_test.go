package count

import (
	"context"
	"testing"

	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/i18n"
)

func inLocale(locale string) context.Context {
	return context.WithValue(context.Background(), ctxkeys.Locale, locale)
}

// The browser writes the selected rows' count itself (formatCount in i18n.js,
// whose test expects the same texts).
func TestACountReadsAsItsLanguageWritesNumbers(t *testing.T) {
	for locale, want := range map[string]string{
		"en": "1,234,567", "fr": "1\u00a0234\u00a0567", "de": "1.234.567", "es": "1.234.567", "pt": "1.234.567", "pt-br": "1.234.567",
		"ja": "1,234,567", "ko": "1,234,567", "zh": "1,234,567", "zh-tw": "1,234,567", "ar": "١٬٢٣٤٬٥٦٧",
	} {
		if got := Text(inLocale(locale), 1234567); got != want {
			t.Errorf("%s: %q, want %q", locale, got, want)
		}
	}
	if got := Text(inLocale("es"), 1234); got != "1.234" {
		t.Errorf("es: %q, want 1.234", got)
	}
}

// A message that takes its count with %d, as an app's own catalogue may, or
// with {0}, reads as one with %s.
func TestAMessageMayTakeACountWithAnyVerb(t *testing.T) {
	previous := i18n.GlobalTranslator
	t.Cleanup(func() { i18n.SetTranslator(previous) })
	i18n.SetTranslator(i18n.NewTranslator("de", "de", i18n.Catalog{"de": {
		"digits": "%d Zeilen", "text": "%s Zeilen", "indexed": "{0} Zeilen",
	}}))
	ctx := inLocale("de")
	for _, key := range []string{"digits", "text", "indexed"} {
		if got := i18n.T(ctx, key, Arg(ctx, 1234)); got != "1.234 Zeilen" {
			t.Errorf("%s: %q, want 1.234 Zeilen", key, got)
		}
	}
}
