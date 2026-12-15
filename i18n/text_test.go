package i18n

import (
	stdcontext "context"
	"maps"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/i18n/translations"
)

type nilRequester struct{ request *http.Request }

func (n *nilRequester) GetRequest() *http.Request { return n.request }

// An application's own text, used as its key, shows in the request's locale
// and stays as written where the locale has no entry.
func TestTextTranslatesApplicationText(t *testing.T) {
	previous := currentTranslator()
	t.Cleanup(func() { SetTranslator(previous) })

	fr := maps.Clone(translations.Fr)
	fr["Upcoming events"] = "Événements à venir"
	SetTranslator(NewTranslator("en", "en", Catalog{"en": translations.En, "fr": fr}))

	french := stdcontext.WithValue(stdcontext.Background(), ctxkeys.Locale, "fr")
	english := stdcontext.WithValue(stdcontext.Background(), ctxkeys.Locale, "en")

	if got := Text(french, "Upcoming events"); got != "Événements à venir" {
		t.Fatalf("French text = %q", got)
	}
	if got := Text(english, "Upcoming events"); got != "Upcoming events" {
		t.Fatalf("English text = %q", got)
	}
	if got := Text(french, "On air"); got != "On air" {
		t.Fatalf("untranslated text = %q", got)
	}
	if _, changed := StaticText(english, "Upcoming events"); changed {
		t.Fatal("English text reported as translated")
	}
	// Key-style text: the locale's entry, else the fallback locale's.
	en := maps.Clone(translations.En)
	en["events.upcoming"] = "Upcoming"
	en["events.on_air"] = "On air"
	fr["events.upcoming"] = "À venir"
	SetTranslator(NewTranslator("en", "en", Catalog{"en": en, "fr": fr}))
	if got := Text(french, "events.upcoming"); got != "À venir" {
		t.Fatalf("French key = %q", got)
	}
	if got := Text(english, "events.upcoming"); got != "Upcoming" {
		t.Fatalf("English key = %q", got)
	}
	if got := Text(french, "events.on_air"); got != "On air" {
		t.Fatalf("key French lacks = %q", got)
	}

	var typedNil *nilRequester
	if got := Text(typedNil, "Upcoming events"); got != "Upcoming events" {
		t.Fatalf("typed nil context text = %q", got)
	}
}

// Resolvables translate static text only when the app turns TranslateText on.
func TestAutoTextFollowsTranslateText(t *testing.T) {
	previous := currentTranslator()
	t.Cleanup(func() { SetTranslator(previous) })

	fr := maps.Clone(translations.Fr)
	fr["Upcoming events"] = "Événements à venir"
	SetTranslator(NewTranslator("en", "en", Catalog{"en": translations.En, "fr": fr}))
	off, on := config.New(), config.New()
	on.TranslateText = true
	french := stdcontext.WithValue(stdcontext.Background(), ctxkeys.Locale, "fr")

	if got, changed := AutoText(config.NewContext(french, off), "Upcoming events"); changed || got != "Upcoming events" {
		t.Fatalf("off: %q, %v", got, changed)
	}
	if got := Text(french, "Upcoming events"); got != "Événements à venir" {
		t.Fatalf("explicit Text with the setting off = %q", got)
	}
	if got, changed := AutoText(config.NewContext(french, on), "Upcoming events"); !changed || got != "Événements à venir" {
		t.Fatalf("on: %q, %v", got, changed)
	}
}

// customContext is an app's own Iridium context that also embeds a
// context.Context, as test doubles do.
type customContext struct {
	stdcontext.Context
	request *http.Request
}

func (c *customContext) GetRequest() *http.Request { return c.request }

// An Iridium context's request carries its app, so AutoText reads the app's
// settings from it, whatever context the value also embeds: none (calling it
// would panic) or one without the app.
func TestAutoTextReadsAnIridiumContextsRequest(t *testing.T) {
	previous := currentTranslator()
	t.Cleanup(func() { SetTranslator(previous) })

	fr := maps.Clone(translations.Fr)
	fr["Upcoming events"] = "Événements à venir"
	SetTranslator(NewTranslator("en", "en", Catalog{"en": translations.En, "fr": fr}))
	on := config.New()
	on.TranslateText = true
	french := stdcontext.WithValue(stdcontext.Background(), ctxkeys.Locale, "fr")
	request := httptest.NewRequestWithContext(config.NewContext(french, on), http.MethodGet, "/", nil)

	for _, embedded := range []struct {
		name string
		ctx  stdcontext.Context
	}{{"none", nil}, {"one without the app", stdcontext.Background()}} {
		ctx := &customContext{Context: embedded.ctx, request: request}
		if got, changed := AutoText(ctx, "Upcoming events"); !changed || got != "Événements à venir" {
			t.Fatalf("embedding %s: %q, %v", embedded.name, got, changed)
		}
	}
}
