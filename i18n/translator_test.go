package i18n

import (
	"regexp"
	"testing"
)

func TestLocaleCatalogsContainEveryEnglishKey(t *testing.T) {
	for locale, catalog := range defaultCatalog {
		if locale == "en" {
			continue
		}
		for key := range defaultCatalog["en"] {
			if _, ok := catalog[key]; !ok {
				t.Errorf("locale %q is missing translation key %q", locale, key)
			}
		}
	}
}

func TestClientCatalogUsesLocaleAndExcludesServerMessages(t *testing.T) {
	previous := GlobalTranslator
	GlobalTranslator = NewTranslator("fr", "en", defaultCatalog)
	t.Cleanup(func() { GlobalTranslator = previous })

	catalog := ClientCatalog()
	if got := catalog["ui.actions.cancel"]; got != "Annuler" {
		t.Fatalf("French client translation = %q", got)
	}
	if _, ok := catalog["validation.required"]; ok {
		t.Fatal("client catalogue should not include validation messages")
	}
}

func TestRegionalLocalesUseBaseCatalogue(t *testing.T) {
	previous := GlobalTranslator
	GlobalTranslator = NewTranslator("ar-SA", "en-US", defaultCatalog)
	t.Cleanup(func() { GlobalTranslator = previous })

	if got := T("ui.actions.cancel"); got != "إلغاء" {
		t.Fatalf("regional Arabic translation = %q", got)
	}
	if got := T("validation.required"); got != "هذا الحقل مطلوب" {
		t.Fatalf("regional Arabic validation = %q", got)
	}
}

func TestDirectionRecognizesRTLLanguageTags(t *testing.T) {
	for _, locale := range []string{"ar", "ar-SA", "fa_IR", "he"} {
		if got := Direction(locale); got != "rtl" {
			t.Errorf("Direction(%q) = %q, want rtl", locale, got)
		}
	}
	for _, locale := range []string{"en", "zh-CN", "ko-KR", "fr"} {
		if got := Direction(locale); got != "ltr" {
			t.Errorf("Direction(%q) = %q, want ltr", locale, got)
		}
	}
}

func TestLocalePlaceholdersMatchEnglish(t *testing.T) {
	placeholder := regexp.MustCompile(`\{(?:\d+|[A-Za-z]+)\}|%[sd]`)
	english := defaultCatalog["en"]

	for locale, catalog := range defaultCatalog {
		if locale == "en" {
			continue
		}
		for key, englishMessage := range english {
			want := placeholder.FindAllString(englishMessage, -1)
			got := placeholder.FindAllString(catalog[key], -1)
			if len(want) != len(got) {
				t.Errorf("locale %q key %q has placeholders %v, want %v", locale, key, got, want)
			}
		}
	}
}

func TestTranslatorFormatsGoAndClientPlaceholders(t *testing.T) {
	previous := GlobalTranslator
	GlobalTranslator = NewTranslator("en", "en", defaultCatalog)
	t.Cleanup(func() { GlobalTranslator = previous })

	if got := T("validation.max_length", 4); got != "Maximum length is 4 characters" {
		t.Fatalf("Go placeholder formatting = %q", got)
	}
	if got := T("ui.table.resize_column", "Name"); got != "Resize Name column" {
		t.Fatalf("client placeholder formatting = %q", got)
	}
}
