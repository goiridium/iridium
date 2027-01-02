// Package ctxkeys names the values Iridium keeps in a request's context, and
// the session values it stores. The cookie names come from the app's config
// (config.IridiumConfig.CookiePrefix).
package ctxkeys

// Key is the type of the request-context keys below. A key of its own type
// can't collide with another package's string key of the same text.
type Key string

// Request-context keys: read them with ctx.Value(ctxkeys.Locale) and set them
// with context.WithValue, never with their text as a plain string.
const (
	Panel     Key = "ir-panel"
	PanelPath Key = "ir-panelPath"
	// User holds the user the auth middleware (RequireUserAccount) found.
	// Code that runs before it, or without it, finds the request's user with
	// guard.FromContext, which asks the app's guard.
	User   Key = "ir-user"
	Locale Key = "ir-locale"
	// CSRF holds the request's CSRF token (the session that keeps it is
	// named by config.IridiumConfig.CSRFCookieName).
	CSRF     Key = "ir-csrf"
	NonceKey Key = "ir-nonce"
	// BrowserOwner holds, as text, the mark of whom the browser's Iridium
	// state belongs to (a keyed hash of the signed-in user's ID, "" for a
	// guest), set by the CSRF middleware. The page names it so the browser
	// can drop saved table state when its user changes.
	BrowserOwner Key = "ir-browser-owner"

	// SessionEnded is true for a guest whose browser's last user was signed
	// out by the end of their session, not by ctx.LogoutUser, set by the CSRF
	// middleware: a login page can say why it is shown.
	SessionEnded Key = "ir-session-ended"
	// AnonymousID holds the anonymous ID (ctx.AnonSession) of a browser that
	// has none yet, set by the CSRF middleware: it goes with the form binding,
	// so requests that arrive together, and a user who signs in again, get
	// the same one.
	AnonymousID Key = "ir-anonymous-id"

	// FEIDOverride lets a host (e.g. the layout manager) render the SAME table or
	// form definition multiple times on one page, each with a distinct front-end
	// id. When present in the request context, FEIDable.ResolveFEID uses it
	// instead of the definition's own FEID, so duplicated components get unique
	// DOM ids, URL namespaces, and SSE targets and stop trampling each other. The
	// client echoes the effective FEID back on its data requests (the "feid"
	// param), which ResolveFEID reads first — keeping the override stable across
	// refreshes without mutating shared definition state.
	FEIDOverride Key = "ir-feid-override"

	// FEIDResolved carries the already-resolved front-end id for the current
	// render, stashed by the form resolver after it runs ResolveFEID once. The
	// form's per-field live routes are generated mid-lifecycle (before the
	// concrete instance exists), so they read this to echo the SAME effective id
	// the form was rendered with — otherwise a live update would re-resolve to a
	// bare host override and drop the grouping prefix, changing the form's DOM id
	// out from under SSE/self-sync. Highest precedence in attribute.liveFEID.
	FEIDResolved Key = "ir-feid-resolved"

	// StandalonePage marks a request for a standalone page (one of a panel's
	// StandalonePages, or a page outside every panel), which renders a
	// document of its own: the panel's Spa middleware leaves its response
	// unwrapped.
	StandalonePage Key = "ir-standalone-page"

	// PageDialogs marks a request for a page whose content opens dialogs, as
	// a table's actions do. A standalone page's shell (root.StandaloneShell)
	// puts them around it, which a panel has around every page.
	PageDialogs Key = "ir-page-dialogs"

	// LoginPage marks a request for the panel's login page, the one at
	// routes.LoginRoute, or for a route of that page: RequireUserAccount lets
	// a guest through to it.
	LoginPage Key = "ir-login-page"

	// ContentNavigation marks a request that replaces the page's #content
	// (ctx.Reload, Redirect, a sidebar link): a standalone page answers it
	// with its content alone.
	ContentNavigation Key = "ir-content-navigation"

	// ErrorHomeURL holds where an error page's link leads, set by the
	// ErrorPages middleware: the panel's root unless the app chose a route.
	ErrorHomeURL Key = "ir-error-home-url"

	// PageWidgets holds the slugs of the widgets of the page a request belongs
	// to, by the names they were given (a map[string]string), for
	// ctx.RefreshWidget.
	PageWidgets Key = "ir-page-widgets"
)

// FormBindingID names the session value that binds form drafts to the
// browser. It is stored in sessions, not a context key, so it stays a plain
// string: changing its text discards everyone's drafts.
const FormBindingID = "ir-form-binding-id"

// SignedOut names the session value, beside the CSRF token, that says the
// browser's last user signed out (ctx.LogoutUser) until someone signs in.
const SignedOut = "ir-signed-out"
