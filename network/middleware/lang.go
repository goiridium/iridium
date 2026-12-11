package middleware

import (
	"context"
	"net/http"

	"github.com/goiridium/iridium/core/auth/user"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/i18n"
)

// Lang resolves the locale for the current request and stores it in request
// context: the signed-in user's locale when authentication has run before it,
// otherwise the locale cookie and the application default. In a panel, list it
// first in PanelMiddleware, before Spa, which renders the page shell (its lang
// attribute and the navigation) with the locale known when Spa runs.
func Lang(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		locale := i18n.DefaultLocale(r.Context())
		if cookie, err := r.Cookie(i18n.LocaleCookieName); err == nil {
			locale = i18n.ResolveLocale(cookie.Value, locale)
		}
		if account, ok := r.Context().Value(ctxkeys.User).(user.IUser); ok {
			if provider, ok := account.(user.LocaleProvider); ok {
				locale = i18n.ResolveLocale(provider.GetLocale(), locale)
			}
		}

		ctx := context.WithValue(r.Context(), ctxkeys.Locale, locale)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
