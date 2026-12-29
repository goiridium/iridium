package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/auth/guard"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/core/report"
	"github.com/goiridium/iridium/i18n"
	"github.com/goiridium/iridium/network/routes"
)

func redirectToLogin(w http.ResponseWriter, r *http.Request, loginPath string) {
	if r.Header.Get("HX-Request") == "true" {
		w.Header().Set("HX-Redirect", loginPath)
		w.Header().Set(routes.SignInHeader, "true")
		w.WriteHeader(http.StatusOK)
		return
	}

	http.Redirect(w, r, loginPath, http.StatusSeeOther)
}

// shownAsPage reports whether the browser loads the answer to r as a page, or
// htmx acts on it, so that a redirect takes the user to sign in. A script's
// own request, such as an upload, would follow the redirect and take the login
// page for its answer. The browser says how a request was made, on a secure
// origin, and Iridium's scripts ask for no page around the answer (Wrap).
func shownAsPage(r *http.Request) bool {
	if r.Header.Get("HX-Request") == "true" {
		return true
	}
	mode := r.Header.Get("Sec-Fetch-Mode")
	return r.Header.Get("Wrap") != "false" && (mode == "" || mode == "navigate")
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

// RequireUserAccount lets through only requests whose user the app's guard
// (config Guard) names, and sends a guest where the guard says to sign in
// (with Iridium's own sign-in, the panel's login page), to come back to the
// page they asked for. A guest's request that isn't for a page, such as an
// upload, is answered with 401. The panel's login routes are let through. A guard
// that keeps sessions alive (guard.Refresher, as sessionguard does) refreshes
// the session of each request let through with a user, except those a page
// makes by itself (routes.BackgroundHeader): a table that polls doesn't keep
// the session of someone who has left. The user is kept on the request
// context (ctxkeys.User) for what runs after it. A guard that fails, or an
// app without a guard, is answered with 500.
func RequireUserAccount(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate, max-age=0")
		w.Header().Set("Pragma", "no-cache")
		w.Header().Set("Expires", "0")

		panelPathVal := r.Context().Value(ctxkeys.PanelPath)
		panelPath, ok := panelPathVal.(string)
		if !ok || panelPath == "" {
			report.Error(r, errors.New("RequireUserAccount: the request has no panel path; use it as a panel's AuthMiddleware"))
			i18n.Error(r.Context(), w, "errors.internal", http.StatusInternalServerError)
			return
		}

		if loginRoute(r) {
			next.ServeHTTP(w, r)
			return
		}

		g := config.From(r.Context()).Guard
		if g == nil {
			report.Error(r, errors.New("RequireUserAccount needs the app's guard (config Guard)"))
			i18n.Error(r.Context(), w, "errors.internal", http.StatusInternalServerError)
			return
		}
		r = guard.WithMemo(g, r)
		u, err := guard.Resolve(g, r)
		if err != nil {
			report.Errorf(r, "finding the request's user failed: %w", err)
			i18n.Error(r.Context(), w, "errors.internal", http.StatusInternalServerError)
			return
		}
		if u == nil && !shownAsPage(r) {
			i18n.Error(r.Context(), w, "errors.session_ended", http.StatusUnauthorized)
			return
		}
		if u == nil {
			redirectToLogin(w, r, g.LoginURL(r, panelPath, returnPage(r, panelPath)))
			return
		}

		if refresher, ok := g.(guard.Refresher); ok && r.Header.Get(routes.BackgroundHeader) != "true" {
			refresher.Refresh(w, r)
		}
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
