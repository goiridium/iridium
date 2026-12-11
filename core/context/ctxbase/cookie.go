package ctxbase

import (
	"net/http"
	"strings"

	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/auth/guard"
	"github.com/goiridium/iridium/core/auth/password"
	"github.com/goiridium/iridium/core/auth/user"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/google/uuid"
	"github.com/gorilla/sessions"
)

var (
	// ErrInvalidCredentials is guard.ErrInvalidCredentials: LoginUser found
	// no account with the identifier and password it was given.
	ErrInvalidCredentials = guard.ErrInvalidCredentials
	// ErrTooManyAttempts is guard.ErrTooManyAttempts: LoginUser refused the
	// sign-in because too many have failed lately.
	ErrTooManyAttempts = guard.ErrTooManyAttempts
)

// appGuard is the app's guard (config Guard), nil without one.
func appGuard() guard.Guard {
	if config.Config == nil {
		return nil
	}
	return config.Config.Guard
}

// LoginUser signs a user in with an identifier (an email address, a
// username) and a password, through the app's guard, which must sign users in
// with a password (guard.PasswordGuard, as sessionguard's does); it returns
// guard.ErrNoPasswordSignIn otherwise. It returns ErrInvalidCredentials for
// an unknown identifier and a wrong password alike, and ErrTooManyAttempts
// when sign-ins are being refused (config LoginThrottle).
//
// Signing in starts this browser's Iridium state over as the new user's: a
// new CSRF token, form drafts and anonymous ID from the next request on, and
// the tables' saved search and filters cleared.
func (c *Context) LoginUser(identifier, password string) (user.IUser, error) {
	g, ok := appGuard().(guard.PasswordGuard)
	if !ok {
		return nil, guard.ErrNoPasswordSignIn
	}
	u, err := g.Login(c.Writer, c.Request, identifier, password)
	if err != nil {
		return nil, err
	}
	c.renewBrowserState()
	return u, nil
}

// LogoutUser signs the request's user out through the app's guard, starts
// this browser's Iridium state over as LoginUser does, and sends the browser
// where the guard says: with Iridium's own sign-in, the panel's login page.
// Sessions are not stored on the server, so that sign-out does not revoke a
// copy of the cookie taken earlier: it keeps working until it expires.
func (c *Context) LogoutUser() error {
	next := joinPanelPath(c.PanelPath(), "/login")
	if g := appGuard(); g != nil {
		to, err := g.Logout(c.Writer, c.Request, c.PanelPath())
		if err != nil {
			return err
		}
		next = to
	}
	c.renewBrowserState()
	c.HardRedirectRaw(next)
	return nil
}

// renewBrowserState starts Iridium's state in this browser over for another
// user: the CSRF token and form binding (issued again on the next request)
// and the anonymous ID toasts go to, and asks its pages to clear the tables'
// saved search and filters, which belong to whoever used it before.
func (c *Context) renewBrowserState() {
	c.DestroyAnonSession()
	c.DestroyCSRFToken()
	c.Trigger("ClearHTMXSession", nil)
}

// ComparePassword reports whether plainPassword is the one hashedPassword was
// made from.
func ComparePassword(hashedPassword, plainPassword string) bool {
	return password.Matches(hashedPassword, plainPassword)
}

// HashPassword hashes a password for storing, as Iridium's sign-in checks it:
// bcrypt, at cost 12.
func HashPassword(plainPassword string) (string, error) {
	return password.Hash(plainPassword)
}

// AnonSession returns the anonymous session ID (UUID/Random String).
// If one does not exist, it creates it and sets the cookie on the response.
// This is NOT meant to be secure. This is just an id associated with any client
// that connects to an Iridium panel which is not authenticated so we can identify it
// to send SSE notifications to. An auth panel identifies clients by their user ID and has no need for this.
func (a *Context) AnonSession() string {
	if cookie, err := a.Request.Cookie(config.Config.AnonCookieName()); err == nil && cookie.Value != "" {
		return cookie.Value
	}

	newID := uuid.New().String()
	// In place of the expiry the CSRF middleware sends when the browser's
	// user changes, which also hid the old ID from this request.
	replaceCookie(a.Writer, sessions.NewCookie(config.Config.AnonCookieName(), newID,
		config.Config.CookieOptions(a.Request, config.Config.GetAnonCookieMaxAge())))
	return newID
}

// GetFormBindingID returns a random ID this browser keeps beside its CSRF
// token, in Iridium's own cookie whatever the app's guard. Form drafts bind
// to it, so a draft is this browser's; it lasts as long as the token, and
// starts over with it when the browser's user changes.
func (a *Context) GetFormBindingID() string {
	if a == nil || a.Request == nil || a.Writer == nil || auth.Store == nil || config.Config == nil {
		return ""
	}
	name := config.Config.CSRFCookieName()
	// The store keeps one session for the request, the one the CSRF
	// middleware issued the token in. A cookie signed by another key or
	// damaged decodes to an empty one, which replaces it.
	session, _ := auth.Store.Get(a.Request, name)
	if session == nil {
		session = sessions.NewSession(auth.Store, name)
	}
	if existing, ok := session.Values[ctxkeys.FormBindingID].(string); ok && existing != "" {
		return existing
	}
	bindingID := uuid.NewString()
	session.Values[ctxkeys.FormBindingID] = bindingID
	maxAge := 0
	if session.Options != nil {
		maxAge = session.Options.MaxAge
	}
	session.Options = config.Config.CookieOptions(a.Request, maxAge)
	if err := session.Save(a.Request, a.Writer); err != nil {
		return ""
	}
	return bindingID
}

// DestroyAnonSession expires the browser's anonymous ID; the next request
// that needs one is given another.
func (c *Context) DestroyAnonSession() {
	replaceCookie(c.Writer, sessions.NewCookie(config.Config.AnonCookieName(), "", config.Config.CookieOptions(c.Request, -1)))
}

// DestroyCSRFToken expires the browser's CSRF token and the form binding kept
// with it; the next request is issued new ones.
func (c *Context) DestroyCSRFToken() {
	// Deleting client-controlled state must not require decoding it first. The
	// cookie may be corrupt or signed with a key from an older deployment.
	// It is deleted with the path and domain the CSRF middleware set it with,
	// in place of the cookie the middleware may have set in this response.
	replaceCookie(c.Writer, sessions.NewCookie(config.Config.CSRFCookieName(), "", config.Config.CookieOptions(c.Request, -1)))
}

// replaceCookie sets cookie on the response in place of any Set-Cookie for
// the same name already there: a browser sent two for one cookie in one
// response may keep either.
func replaceCookie(w http.ResponseWriter, cookie *http.Cookie) {
	h := w.Header()
	prefix := cookie.Name + "="
	var kept []string
	for _, line := range h.Values("Set-Cookie") {
		if !strings.HasPrefix(line, prefix) {
			kept = append(kept, line)
		}
	}
	h.Del("Set-Cookie")
	for _, line := range kept {
		h.Add("Set-Cookie", line)
	}
	http.SetCookie(w, cookie)
}
