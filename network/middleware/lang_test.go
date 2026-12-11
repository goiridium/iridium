package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/auth/user"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/i18n"
)

type localeMiddlewareUser struct {
	locale string
}

func (u localeMiddlewareUser) GetID() string     { return user.FormatID(1) }
func (u localeMiddlewareUser) GetLocale() string { return u.locale }

func TestLangUsesAccountLocale(t *testing.T) {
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
	cfg := config.New()
	cfg.AppLocale = "de"

	var gotLocale string
	handler := Lang(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		gotLocale, _ = r.Context().Value(ctxkeys.Locale).(string)
	}))
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	handler.ServeHTTP(httptest.NewRecorder(), request.WithContext(config.NewContext(request.Context(), cfg)))

	if gotLocale != "de" {
		t.Fatalf("resolved locale = %q, want de", gotLocale)
	}
}

func TestLangUsesLocaleCookieWhenAccountPreferenceIsUnavailable(t *testing.T) {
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
