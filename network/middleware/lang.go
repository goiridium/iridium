package middleware

import (
	"context"
	"net/http"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/auth/guard"
	"github.com/goiridium/iridium/core/auth/user"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/i18n"
)

// Lang resolves the locale for the current request and stores it in request
// context: the signed-in user's locale (user.LocaleProvider), whom it asks the
// app's guard for when no auth middleware has run before it, otherwise the
// locale cookie and the application default. A guard that fails leaves the
// locale to the cookie and the default. In a panel, list it first in
// PanelMiddleware, before Spa, which renders the page shell (its lang
// attribute and the navigation) with the locale known when Spa runs.
func Lang(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		locale := i18n.DefaultLocale(r.Context())
		if cookie, err := r.Cookie(i18n.LocaleCookieName); err == nil {
			locale = i18n.ResolveLocale(cookie.Value, locale)
		}
		// The guard is asked once for the request, here and after.
		r = guard.WithMemo(config.From(r.Context()).Guard, r)
		if account, err := guard.FromContext(r.Context()); err == nil && account != nil {
			if provider, ok := account.(user.LocaleProvider); ok {
				locale = i18n.ResolveLocale(provider.GetLocale(), locale)
			}
		}

		ctx := context.WithValue(r.Context(), ctxkeys.Locale, locale)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
