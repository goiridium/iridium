package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/auth/guard"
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

// In a panel Lang runs before the auth middleware, which hadn't named the
// user yet, so a signed-in user's own locale never applied there. Lang asks
// the app's guard, once for the request.
func TestLangAsksTheAppsGuardForTheUsersLocale(t *testing.T) {
	cfg := config.New()
	g := &outsideGuard{user: localeMiddlewareUser{locale: "fr-CA"}}
	cfg.Guard = g

	var gotLocale string
	var later user.IUser
	handler := Lang(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		gotLocale, _ = r.Context().Value(ctxkeys.Locale).(string)
		later, _ = guard.Resolve(g, r)
	}))
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	handler.ServeHTTP(httptest.NewRecorder(), request.WithContext(config.NewContext(request.Context(), cfg)))

	if gotLocale != "fr" {
		t.Fatalf("resolved locale = %q, want the user's, fr", gotLocale)
	}
	if later == nil || g.asked != 1 {
		t.Fatalf("the guard was asked %d times and later named %v; want once, and the user", g.asked, later)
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
