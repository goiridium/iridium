package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/goiridium/iridium/core/auth/user"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/i18n"
)

type localeMiddlewareUser struct {
	locale string
}

func (u localeMiddlewareUser) GetID() string                              { return user.FormatID(1) }
func (u localeMiddlewareUser) GetIdentifier() string                      { return "locale-user" }
func (u localeMiddlewareUser) GetPasswordHash() string                    { return "" }
func (u localeMiddlewareUser) GetByID(string) (user.IUser, error)         { return u, nil }
func (u localeMiddlewareUser) GetByIdentifier(string) (user.IUser, error) { return u, nil }
func (u localeMiddlewareUser) GetLocale() string                          { return u.locale }

func TestLangUsesAccountLocale(t *testing.T) {
	previous := i18n.GlobalTranslator
	i18n.SetDefaultLocale("en")
	t.Cleanup(func() { i18n.GlobalTranslator = previous })

	var gotLocale string
	handler := Lang(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		gotLocale, _ = r.Context().Value(ctxkeys.Locale).(string)
	}))

	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request = request.WithContext(context.WithValue(request.Context(), ctxkeys.User, user.IUser(localeMiddlewareUser{locale: "fr-CA"})))
	handler.ServeHTTP(httptest.NewRecorder(), request)

	if gotLocale != "fr" {
		t.Fatalf("resolved locale = %q, want fr", gotLocale)
	}
}

func TestLangFallsBackToApplicationDefault(t *testing.T) {
	previous := i18n.GlobalTranslator
	i18n.SetDefaultLocale("de")
	t.Cleanup(func() { i18n.GlobalTranslator = previous })

	var gotLocale string
	handler := Lang(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		gotLocale, _ = r.Context().Value(ctxkeys.Locale).(string)
	}))
	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))

	if gotLocale != "de" {
		t.Fatalf("resolved locale = %q, want de", gotLocale)
	}
}

func TestLangUsesLocaleCookieWhenAccountPreferenceIsUnavailable(t *testing.T) {
	previous := i18n.GlobalTranslator
	i18n.SetDefaultLocale("en")
	t.Cleanup(func() { i18n.GlobalTranslator = previous })

	var gotLocale string
	handler := Lang(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		gotLocale, _ = r.Context().Value(ctxkeys.Locale).(string)
	}))

	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.AddCookie(&http.Cookie{Name: i18n.LocaleCookieName, Value: "ja-JP"})
	handler.ServeHTTP(httptest.NewRecorder(), request)

	if gotLocale != "ja" {
		t.Fatalf("cookie locale = %q, want ja", gotLocale)
	}
}
