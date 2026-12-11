package iridium

import (
	"bytes"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/i18n"
	"github.com/goiridium/iridium/i18n/translations"
	"github.com/goiridium/iridium/network/middleware"
)

// An app installs its own catalogue with i18n.SetTranslator at startup, as
// the function's comment says. Initialize then replaced it with the built-in
// catalogue (SetDefaultLocale), and a locale only the app provides was
// normalised away to the default on every request, so the app's strings were
// never shown.
func TestInitializeKeepsTheAppTranslations(t *testing.T) {
	previousApp, previousTranslator := App, i18n.GlobalTranslator
	t.Cleanup(func() {
		App = previousApp
		i18n.SetTranslator(previousTranslator)
	})

	i18n.SetTranslator(i18n.NewTranslator("en", "en", i18n.Catalog{
		"en": translations.En,
		"it": {"ui.actions.cancel": "Annulla"},
	}))
	cfg := config.New()
	cfg.AppKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x11}, 64))
	cfg.AppEncryptionKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x22}, 32))
	cfg.AppEnv = config.EnvTest
	NewApp(cfg).Initialize(http.NewServeMux())

	var got string
	handler := middleware.Lang(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		got = i18n.T(r, "ui.actions.cancel")
	}))
	request := httptest.NewRequest(http.MethodGet, "/admin", nil)
	request.AddCookie(&http.Cookie{Name: i18n.LocaleCookieName, Value: "it"})
	handler.ServeHTTP(httptest.NewRecorder(), request)

	if got != "Annulla" {
		t.Fatalf("an Italian request got %q, want the app's %q", got, "Annulla")
	}
}

// An app's translator falls back to English for keys its Italian catalogue
// lacks (SetTranslator(NewTranslator("it", "en", ...))). Initialize set the
// default locale with SetDefaultLocale, which replaced the fallback with
// AppLocale too, so a key the Italian catalogue lacks showed as its raw key.
// The fallback is kept, and AppLocale is the app's default locale.
func TestInitializeKeepsTheTranslatorsFallbackLocale(t *testing.T) {
	previousApp, previousTranslator := App, i18n.GlobalTranslator
	t.Cleanup(func() {
		App = previousApp
		i18n.SetTranslator(previousTranslator)
	})

	i18n.SetTranslator(i18n.NewTranslator("it", "en", i18n.Catalog{
		"en": translations.En,
		"it": {"ui.actions.cancel": "Annulla"},
	}))
	cfg := config.New()
	cfg.AppKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x11}, 64))
	cfg.AppEncryptionKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x22}, 32))
	cfg.AppEnv = config.EnvTest
	cfg.AppLocale = "it"
	ctx := NewApp(cfg).Initialize(http.NewServeMux()).Context(t.Context())

	if got := i18n.DefaultLocale(ctx); got != "it" {
		t.Errorf("the default locale is %q, want AppLocale it", got)
	}
	if got := i18n.T(ctx, "ui.actions.cancel"); got != "Annulla" {
		t.Errorf("an Italian key gave %q", got)
	}
	if got, want := i18n.T(ctx, "validation.required"), translations.En["validation.required"]; got != want {
		t.Errorf("a key Italian lacks gave %q, want the English fallback %q", got, want)
	}
}

// The default locale and TranslateText were package i18n's, which the app
// initialized last set, so two apps both had the second's. Each app's
// requests and Context carry its own.
func TestEachAppHasItsOwnLocaleAndTextTranslation(t *testing.T) {
	previousApp := App
	t.Cleanup(func() { App = previousApp })
	newApp := func(locale string, translateText bool) *IridiumApp {
		cfg := keyedConfig()
		cfg.AppEnv = config.EnvTest
		cfg.AppLocale = locale
		cfg.TranslateText = translateText
		app := NewApp(cfg).Initialize(http.NewServeMux())
		t.Cleanup(app.Broker().Close)
		return app
	}
	french, german := newApp("fr", true), newApp("de", false)

	for _, tc := range []struct {
		app        *IridiumApp
		locale     string
		cancel     string
		translated bool
	}{
		{french, "fr", translations.Fr["ui.actions.cancel"], true},
		{german, "de", translations.De["ui.actions.cancel"], false},
	} {
		ctx := tc.app.Context(t.Context())
		if got := i18n.DefaultLocale(ctx); got != tc.locale {
			t.Errorf("an app whose AppLocale is %s has the default locale %q", tc.locale, got)
		}
		if got := i18n.T(ctx, "ui.actions.cancel"); got != tc.cancel {
			t.Errorf("an app whose AppLocale is %s translated %q", tc.locale, got)
		}
		if _, translated := i18n.AutoText(ctx, "ui.actions.cancel"); translated != tc.translated {
			t.Errorf("the %s app translated its static text: %t, want %t", tc.locale, translated, tc.translated)
		}
	}
}
