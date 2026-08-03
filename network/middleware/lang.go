package middleware

import (
	"context"
	"net/http"

	"github.com/iridiumgo/iridium/core/auth/user"
	"github.com/iridiumgo/iridium/core/context/ctxkeys"
	"github.com/iridiumgo/iridium/i18n"
)

// Lang resolves the locale for the current request and stores it in request
// context. Place it after authentication middleware when account preferences
// should be used; otherwise the locale cookie and application default apply.
func Lang(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		locale := i18n.DefaultLocale()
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
