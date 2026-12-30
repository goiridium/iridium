package i18n

import (
	"context"
	"encoding/json"
	"maps"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/i18n/translations"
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

	catalog := ClientCatalog(context.WithValue(context.Background(), ctxkeys.Locale, "fr"))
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

	arabic := context.WithValue(context.Background(), ctxkeys.Locale, "ar-SA")
	if got := T(arabic, "ui.actions.cancel"); got != "إلغاء" {
		t.Fatalf("regional Arabic translation = %q", got)
	}
	if got := T(arabic, "validation.required"); got != "هذا الحقل مطلوب" {
		t.Fatalf("regional Arabic validation = %q", got)
	}
}

func TestDirectionRecognizesRTLLanguageTags(t *testing.T) {
	for _, locale := range []string{"ar", "ar-SA", "ckb", "fa_IR", "he"} {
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

// "Maximum length is 1 characters", and in Arabic a noun whose form changes
// with every few numbers: the length is told as a label and a number instead.
func TestLengthMessagesReadRightForEveryNumber(t *testing.T) {
	previous := GlobalTranslator
	GlobalTranslator = NewTranslator("en", "en", defaultCatalog)
	t.Cleanup(func() { GlobalTranslator = previous })

	// The nouns that need another form after some numbers. The other languages
	// have one form for all of them.
	nouns := map[string]string{"en": "characters", "fr": "caractères", "es": "caracteres", "pt": "caracteres", "ar": "حرفًا"}
	for locale, noun := range nouns {
		ctx := context.WithValue(context.Background(), ctxkeys.Locale, locale)
		for _, key := range []string{"validation.min_length", "validation.max_length"} {
			if got := T(ctx, key, 1); strings.Contains(got, "1 "+noun) {
				t.Errorf("%s in %q reads %q", key, locale, got)
			}
			if got := T(ctx, key, 27); !strings.Contains(got, "27") {
				t.Errorf("%s in %q reads %q, without its number", key, locale, got)
			}
		}
		if got := T(ctx, "validation.length_between", 2, 5); locale == "ar" && strings.Contains(got, "5 "+noun) {
			t.Errorf("validation.length_between in %q reads %q", locale, got)
		}
	}
}

func TestTranslatorFormatsGoAndClientPlaceholders(t *testing.T) {
	previous := GlobalTranslator
	GlobalTranslator = NewTranslator("en", "en", defaultCatalog)
	t.Cleanup(func() { GlobalTranslator = previous })

	if got := T("validation.max_length", 4); got != "Maximum number of characters: 4" {
		t.Fatalf("Go placeholder formatting = %q", got)
	}
	if got := T("ui.table.resize_column", "Name"); got != "Resize Name column" {
		t.Fatalf("client placeholder formatting = %q", got)
	}
}

func TestTranslatorUsesRequestLocaleWithoutMutatingGlobalDefault(t *testing.T) {
	previous := GlobalTranslator
	GlobalTranslator = NewTranslator("en", "en", defaultCatalog)
	t.Cleanup(func() { GlobalTranslator = previous })

	ctx := context.WithValue(context.Background(), ctxkeys.Locale, "fr")
	if got := T(ctx, "ui.actions.cancel"); got != "Annuler" {
		t.Fatalf("request translation = %q, want French", got)
	}
	if got := T("ui.actions.cancel"); got != "Cancel" {
		t.Fatalf("default translation = %q, want English", got)
	}
	if got := ClientCatalog(ctx)["ui.actions.cancel"]; got != "Annuler" {
		t.Fatalf("request client translation = %q, want French", got)
	}
}

func TestResolveLocaleValidatesAccountPreference(t *testing.T) {
	if got := ResolveLocale("fr-CA", "de"); got != "fr" {
		t.Fatalf("ResolveLocale(fr-CA) = %q, want fr", got)
	}
	if got := ResolveLocale("not-a-locale", "de"); got != "de" {
		t.Fatalf("invalid preferred locale fallback = %q, want de", got)
	}
	if got := ResolveLocale("pt-BR", "en"); got != "pt-br" {
		t.Fatalf("regional Portuguese locale = %q, want pt-br", got)
	}
}

// HourIncrement's message was a copy of MinuteIncrement's in every locale,
// so a time with the wrong hour told the user to fix the minutes.
func TestHourIncrementMessageIsAboutHours(t *testing.T) {
	for locale, catalog := range defaultCatalog {
		if hour, minute := catalog["validation.hour_increment"], catalog["validation.minute_increment"]; hour == minute {
			t.Errorf("locale %q: validation.hour_increment is the minute message %q", locale, hour)
		}
	}
	if got := defaultCatalog["en"]["validation.hour_increment"]; got != "Hours must be in increments of %d" {
		t.Errorf("English hour_increment = %q", got)
	}
}

// A wizard on a narrow phone has a line of about 42 letters for this message,
// under its buttons. Three languages took more.
func TestTheMessageOfAWaitingSaveFitsOneLine(t *testing.T) {
	for locale, catalog := range defaultCatalog {
		message := catalog["ui.form.saving_after_uploads"]
		if length := utf8.RuneCountInString(message); length > 42 {
			t.Errorf("locale %q: %q has %d letters", locale, message, length)
		}
	}
}

// AlphaDash accepts digits, but its message said only letters, dashes and
// underscores were allowed. Each catalogue names numbers with the word its
// AlphaNumeric message uses.
func TestAlphaDashMessageAllowsNumbers(t *testing.T) {
	numbers := map[string]string{
		"en": "numbers", "de": "Zahlen", "es": "números", "pt": "números", "fr": "chiffres",
		"ar": "الأرقام", "ja": "数字", "ko": "숫자", "zh": "数字",
	}
	for locale, catalog := range defaultCatalog {
		word, ok := numbers[locale]
		if !ok {
			t.Errorf("locale %q: this test has no word for numbers", locale)
			continue
		}
		if !strings.Contains(catalog["validation.alpha_num"], word) {
			t.Errorf("locale %q: validation.alpha_num %q doesn't use %q", locale, catalog["validation.alpha_num"], word)
		}
		if !strings.Contains(catalog["validation.alpha_dash"], word) {
			t.Errorf("locale %q: validation.alpha_dash %q doesn't mention numbers (%q)", locale, catalog["validation.alpha_dash"], word)
		}
	}
}

// Every page built the client catalogue and encoded it again: a scan of the
// whole catalogue and a 9 kB JSON encoding for each page load.
func TestClientCatalogJSONIsEncodedOncePerLocale(t *testing.T) {
	previous := GlobalTranslator
	GlobalTranslator = NewTranslator("en", "en", defaultCatalog)
	t.Cleanup(func() { GlobalTranslator = previous })

	french := context.WithValue(context.Background(), ctxkeys.Locale, "fr")
	for _, tc := range []struct {
		ctx  context.Context
		want string
	}{{context.Background(), "Cancel"}, {french, "Annuler"}} {
		var decoded map[string]string
		if err := json.Unmarshal([]byte(ClientCatalogJSON(tc.ctx)), &decoded); err != nil {
			t.Fatal(err)
		}
		if got := decoded["ui.actions.cancel"]; got != tc.want {
			t.Fatalf("ui.actions.cancel = %q, want %q", got, tc.want)
		}
		if !reflect.DeepEqual(decoded, ClientCatalog(tc.ctx)) {
			t.Fatal("the encoded catalogue differs from ClientCatalog")
		}
	}

	if allocs := testing.AllocsPerRun(100, func() { _ = ClientCatalogJSON(french) }); allocs > 2 {
		t.Fatalf("ClientCatalogJSON allocated %.0f times a call, want at most 2: it is encoding again", allocs)
	}
}

// Another translator has another catalogue; its pages must not carry the
// first one's strings.
func TestClientCatalogJSONFollowsTheTranslator(t *testing.T) {
	previous := GlobalTranslator
	t.Cleanup(func() { GlobalTranslator = previous })

	GlobalTranslator = NewTranslator("en", "en", Catalog{"en": {"ui.actions.cancel": "Cancel"}})
	if got := ClientCatalogJSON(); got != `{"ui.actions.cancel":"Cancel"}` {
		t.Fatalf("first translator: %s", got)
	}
	GlobalTranslator = NewTranslator("en", "en", Catalog{"en": {"ui.actions.cancel": "Never mind"}})
	if got := ClientCatalogJSON(); got != `{"ui.actions.cancel":"Never mind"}` {
		t.Fatalf("second translator: %s", got)
	}
}

// The browser keeps a chosen locale only if the page lists it, so a page
// must list a language the app's catalogue adds.
func TestClientLocalesListsTheCatalogue(t *testing.T) {
	previous := GlobalTranslator
	t.Cleanup(func() { GlobalTranslator = previous })

	GlobalTranslator = NewTranslator("en", "en", defaultCatalog)
	if got, want := ClientLocales(), "ar de en es fr ja ko pt pt-br zh zh-tw"; got != want {
		t.Fatalf("built-in catalogue: ClientLocales() = %q, want %q", got, want)
	}

	catalog := Catalog{"en": translations.En, "it": {"ui.actions.cancel": "Annulla"}, "pt_BR": {}}
	GlobalTranslator = NewTranslator("it", "en", catalog)
	if got, want := ClientLocales(), "en it"; got != want {
		t.Fatalf("app catalogue: ClientLocales() = %q, want %q", got, want)
	}
}

// Language tags are written fr-CA and read without regard to case, but a
// request's locale is lower case: an app's catalogue spelled the usual way
// must still be the one its readers get.
func TestACatalogueLocaleIsChosenHoweverItIsSpelled(t *testing.T) {
	previous := currentTranslator()
	t.Cleanup(func() { SetTranslator(previous) })

	canadian := maps.Clone(translations.Fr)
	canadian["ui.actions.submit"] = "Soumettre"
	SetTranslator(NewTranslator("en", "en", Catalog{"en": translations.En, "fr": translations.Fr, "fr-CA": canadian}))

	for _, requested := range []string{"fr-CA", "fr_CA", "fr-ca"} {
		ctx := context.WithValue(context.Background(), ctxkeys.Locale, requested)
		if got := Locale(ctx); got != "fr-ca" {
			t.Errorf("Locale(%q) = %q, want fr-ca", requested, got)
		}
		if got := T(ctx, "ui.actions.submit"); got != "Soumettre" {
			t.Errorf("T(%q, ui.actions.submit) = %q, want the app's Soumettre", requested, got)
		}
	}
	if got := ClientLocales(); !strings.Contains(" "+got+" ", " fr-ca ") {
		t.Errorf("ClientLocales() = %q, want fr-ca among them", got)
	}

	// An entry already spelled as requests are wins over one that isn't.
	SetTranslator(NewTranslator("en", "en", Catalog{"en": translations.En, "fr-CA": {"ui.actions.submit": "Soumettre"}, "fr-ca": {"ui.actions.submit": "Envoyer"}}))
	if got := T(context.WithValue(context.Background(), ctxkeys.Locale, "fr-CA"), "ui.actions.submit"); got != "Envoyer" {
		t.Errorf("with fr-CA and fr-ca entries, T = %q, want fr-ca's Envoyer", got)
	}
}

// A regional entry holds what differs from its language's. A key it lacks
// comes from the language, then from the fallback, in the browser's strings
// and an app's own text as on the server.
func TestARegionalCatalogueFallsBackToItsLanguage(t *testing.T) {
	previous := currentTranslator()
	t.Cleanup(func() { SetTranslator(previous) })

	french := maps.Clone(translations.Fr)
	french["Customer"] = "Client"
	SetTranslator(NewTranslator("en", "en", Catalog{"en": translations.En, "fr": french, "fr-ca": {"ui.actions.submit": "Soumettre"}}))
	ctx := context.WithValue(context.Background(), ctxkeys.Locale, "fr-CA")

	if got := T(ctx, "ui.actions.cancel"); got != "Annuler" {
		t.Errorf("T(ui.actions.cancel) = %q, want French", got)
	}
	client := ClientCatalog(ctx)
	if got := client["ui.actions.submit"]; got != "Soumettre" {
		t.Errorf("browser's ui.actions.submit = %q, want the regional Soumettre", got)
	}
	if got := client["ui.actions.cancel"]; got != "Annuler" {
		t.Errorf("browser's ui.actions.cancel = %q, want French", got)
	}
	if got := Text(ctx, "Customer"); got != "Client" {
		t.Errorf("Text(Customer) = %q, want French", got)
	}
}

func BenchmarkClientCatalogJSON(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		_ = ClientCatalogJSON()
	}
}

func BenchmarkClientCatalogEncodedEachTime(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		_, _ = json.Marshal(ClientCatalog())
	}
}
