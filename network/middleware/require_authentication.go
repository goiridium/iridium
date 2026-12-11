package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/auth/user"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/core/logger"
	"github.com/goiridium/iridium/i18n"
)

func redirectToLogin(w http.ResponseWriter, r *http.Request, loginPath string) {
	if r.Header.Get("HX-Request") == "true" {
		w.Header().Set("HX-Redirect", loginPath)
		w.WriteHeader(http.StatusOK)
		return
	}

	http.Redirect(w, r, loginPath, http.StatusSeeOther)
}

// loginRoute reports whether the route that matched r is the panel's login
// page or one of its routes. The panel strips its prefix before routing, so
// these are registered as /login and /login/... whatever the panel's path.
// It reads the matched pattern, not the path, so that another route a path
// under /login happens to match (such as /{team}/board) still needs a session.
func loginRoute(r *http.Request) bool {
	pattern := r.Pattern
	if i := strings.IndexAny(pattern, " \t"); i >= 0 {
		pattern = strings.TrimLeft(pattern[i:], " \t")
	}
	if i := strings.IndexByte(pattern, '/'); i > 0 {
		pattern = pattern[i:]
	}
	return pattern == "/login" || strings.HasPrefix(pattern, "/login/")
}

func RequireUserAccount(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate, max-age=0")
		w.Header().Set("Pragma", "no-cache")
		w.Header().Set("Expires", "0")

		panelPathVal := r.Context().Value(ctxkeys.PanelPath)
		panelPath, ok := panelPathVal.(string)
		if !ok || panelPath == "" {
			logger.Error("[All] panel path missing or invalid")
			i18n.Error(r.Context(), w, "errors.internal", http.StatusInternalServerError)
			return
		}

		loginPath := loginPage(panelPath, returnPage(r, panelPath))
		if loginRoute(r) {
			next.ServeHTTP(w, r)
			return
		}

		// Load session
		session, err := auth.Store.Get(r, config.Config.SessionCookieName())
		if err != nil {
			// A decode error here almost always means the cookie was signed by a
			// different Iridium instance (different secret key) or is otherwise
			// corrupt. Returning a 500 leaves the browser holding an undecodable
			// cookie, so the page never renders and the only escape is manually
			// clearing local storage. Instead, expire the bad cookie and redirect
			// to login so the user can establish a fresh, valid session.
			logger.Warn("[All] Failed to load session, clearing stale cookie: %v", err)
			if session != nil {
				session.Options = config.Config.CookieOptions(r, -1)
				if saveErr := session.Save(r, w); saveErr != nil {
					logger.Error("[All] Failed to clear stale session cookie: %v", saveErr)
				}
			}
			redirectToLogin(w, r, loginPath)
			return
		}

		// The session must be unexpired and name a user that still exists;
		// user.SessionUser is the same check ctx.User() makes elsewhere.
		u, err := user.SessionUser(session.Values, time.Now())
		switch {
		case errors.Is(err, user.ErrNoUserType):
			logger.Error("[All] no user type is registered (user.RegisterType)")
			i18n.Error(r.Context(), w, "errors.internal", http.StatusInternalServerError)
			return
		case errors.Is(err, user.ErrNoSessionUser), errors.Is(err, user.ErrSessionExpired):
			redirectToLogin(w, r, loginPath)
			return
		case err != nil:
			logger.Warn("[All] session user not found: %v", err)
			redirectToLogin(w, r, loginPath)
			return
		}

		// ---- Attach user to request context ----
		ctx := context.WithValue(r.Context(), ctxkeys.User, u)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// returnPage is the page a guest comes back to after signing in: the page an
// htmx request was made from (HX-Current-Url, on this site), or the page a GET
// asked for. Any other request returns to the panel's root, since the route
// it named may answer only that method.
func returnPage(r *http.Request, panelPath string) string {
	if current := r.Header.Get("HX-Current-Url"); current != "" {
		if u, err := url.Parse(current); err == nil && (u.Host == "" || u.Host == r.Host) && strings.HasPrefix(u.Path, "/") {
			return u.RequestURI()
		}
		return panelPath
	}
	if r.Method == http.MethodGet || r.Method == http.MethodHead {
		return requestedPage(r, panelPath)
	}
	return panelPath
}

// requestedPage is the path and query the browser asked for. The panel
// routes r with its prefix stripped (http.StripPrefix), which leaves the
// request line, r.RequestURI, as the browser sent it.
func requestedPage(r *http.Request, panelPath string) string {
	if r.RequestURI != "" {
		if u, err := url.ParseRequestURI(r.RequestURI); err == nil && strings.HasPrefix(u.Path, "/") {
			return u.RequestURI()
		}
	}
	return panelPath + r.URL.RequestURI()
}

// loginPage is the panel's own login page, asked to return to page once the
// user signs in (ctxbase.Context.ReturnPage), unless page is the panel's root.
func loginPage(panelPath, page string) string {
	login := panelPath + "/login"
	if page == "" || page == panelPath || page == panelPath+"/" {
		return login
	}
	return login + "?" + url.Values{"return": {page}}.Encode()
}
