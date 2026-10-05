package iridium

import (
	"bytes"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/i18n"
	"github.com/iridiumgo/iridium/i18n/translations"
	"github.com/iridiumgo/iridium/network/middleware"
)

// An app installs its own catalogue with i18n.SetTranslator at startup, as
// the function's comment says. Initialize then replaced it with the built-in
// catalogue (SetDefaultLocale), and a locale only the app provides was
// normalised away to the default on every request, so the app's strings were
// never shown.
func TestInitializeKeepsTheAppTranslations(t *testing.T) {
	previousConfig, previousApp, previousTranslator := config.Config, App, i18n.GlobalTranslator
	t.Cleanup(func() {
		config.Config, App = previousConfig, previousApp
		i18n.SetTranslator(previousTranslator)
	})

	i18n.SetTranslator(i18n.NewTranslator("en", "en", i18n.Catalog{
		"en": translations.En,
		"it": {"ui.actions.cancel": "Annulla"},
	}))
	cfg := config.NewIridiumConfig()
	cfg.AppKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x11}, 64))
	cfg.AppEncryptionKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x22}, 32))
	cfg.AppEnv = "test"
	NewIridiumApp(cfg).Initialize(http.NewServeMux())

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
