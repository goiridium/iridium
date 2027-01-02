package ctxbase

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"
	"uuid"

	"github.com/goiridium/iridium/core/auth/guard"
	"github.com/goiridium/iridium/core/auth/password"
	"github.com/goiridium/iridium/core/auth/user"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/core/logger"
	"github.com/goiridium/iridium/network/routes"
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

// appGuard is the guard of the app the request belongs to (config Guard),
// nil without one.
func (a *Context) appGuard() guard.Guard {
	return a.Config().Guard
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
// the tables' saved search and filters cleared. The user who was the last to
// be signed in here gets their token, drafts and anonymous ID back, so the
// forms they left open in other tabs still save (middleware.CSRF does this).
func (c *Context) LoginUser(identifier, password string) (user.IUser, error) {
	g, ok := c.appGuard().(guard.PasswordGuard)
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
// The streams of the browser's other tabs end with its next request.
// Sessions are not stored on the server, so that sign-out does not revoke a
// copy of the cookie taken earlier: it keeps working until it expires.
func (c *Context) LogoutUser() error {
	next := joinPanelPath(c.PanelPath(), routes.LoginRoute)
	if g := c.appGuard(); g != nil {
		to, err := g.Logout(c.Writer, c.Request, c.PanelPath())
		if err != nil {
			return err
		}
		next = to
	}
	c.renewBrowserState()
	c.markSignedOut()
	c.HardRedirectRaw(next)
	return nil
}

// renewBrowserState starts Iridium's state in this browser over for another
// user: the CSRF token and form binding, the anonymous ID toasts go to, and
// the tables' saved search and filters, which belong to whoever used it
// before. Behind the CSRF middleware the cookies are left to it: it renews
// them on the browser's next request, once it knows whose that is, so that
// a user who signs in again keeps their own.
func (c *Context) renewBrowserState() {
	c.Trigger("ClearHTMXSession", nil)
	if c.behindCSRF() {
		return
	}
	c.DestroyAnonSession()
	c.DestroyCSRFToken()
}

// behindCSRF reports whether the CSRF middleware handled the request.
func (c *Context) behindCSRF() bool {
	return c.Request.Context().Value(ctxkeys.CSRF) != nil
}

// markSignedOut records, beside the CSRF token, that the browser's user
// signed out, so that a login page doesn't say their session ended
// (ctxkeys.SessionEnded).
func (c *Context) markSignedOut() {
	if !c.behindCSRF() {
		return
	}
	cfg := c.Config()
	session, _ := cfg.CookieStore().Get(c.Request, cfg.CSRFCookieName())
	if session == nil {
		return
	}
	session.Values[ctxkeys.SignedOut] = true
	dropCookie(c.Writer, cfg.CSRFCookieName())
	if err := session.Save(c.Request, c.Writer); err != nil {
		logger.Warn("LogoutUser: recording the sign-out failed: %v", err)
	}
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
	cfg := a.Config()
	if cookie, err := a.Request.Cookie(cfg.AnonCookieName()); err == nil && cookie.Value != "" {
		return cookie.Value
	}

	newID, _ := a.Request.Context().Value(ctxkeys.AnonymousID).(string)
	if newID == "" {
		newID = uuid.New().String()
	}
	// In place of the expiry the CSRF middleware sends when the browser's
	// user changes, which also hid the old ID from this request.
	replaceCookie(a.Writer, sessions.NewCookie(cfg.AnonCookieName(), newID,
		cfg.CookieOptions(a.Request, cfg.GetAnonCookieMaxAge())))
	return newID
}

// GetFormBindingID returns a random ID this browser keeps beside its CSRF
// token, in Iridium's own cookie whatever the app's guard. Form drafts bind
// to it, so a draft is this browser's; it lasts as long as the token, and
// starts over with it when the browser's user changes. A user who signs in
// again gets it back with the token (middleware.CSRF).
func (a *Context) GetFormBindingID() string {
	if a == nil || a.Request == nil || a.Writer == nil {
		return ""
	}
	if shared, ok := a.Request.Context().Value(sharedBinding{}).(func() string); ok {
		return shared()
	}
	cfg := a.Config()
	store, name := cfg.CookieStore(), cfg.CSRFCookieName()
	// The store keeps one session for the request, the one the CSRF
	// middleware issued the token in. A cookie signed by another key or
	// damaged decodes to an empty one, which replaces it.
	session, _ := store.Get(a.Request, name)
	if session == nil {
		session = sessions.NewSession(store, name)
	}
	if existing, ok := session.Values[ctxkeys.FormBindingID].(string); ok && existing != "" {
		return existing
	}
	bindingID := uuid.New().String()
	session.Values[ctxkeys.FormBindingID] = bindingID
	maxAge := 0
	if session.Options != nil {
		maxAge = session.Options.MaxAge
	}
	session.Options = cfg.CookieOptions(a.Request, maxAge)
	if err := session.Save(a.Request, a.Writer); err != nil {
		return ""
	}
	return bindingID
}

// sharedBinding is the context key of the form binding the copies of a request
// share (OwnRequests), a func() string.
type sharedBinding struct{}

// OwnRequests is for work of the request r that several goroutines do at the
// same time: it returns what makes each of them a copy of r. A copy parses its
// own form values, and a cookie session read through it (config CookieStore)
// is its own: the sessions library keeps a request's in a map without a lock.
// It reads its sessions from the cookies the browser would send next, r's and
// those set on the response w so far.
//
// Make every copy before the work begins. The forms among it share one
// binding (GetFormBindingID), and a browser that has none is given it on w.
func OwnRequests(w http.ResponseWriter, r *http.Request) func() *http.Request {
	// The binding's session is r's. The library gives a request its sessions
	// when first asked for one, by writing to it: now, before others read it.
	sessions.GetRegistry(r)
	ctx := context.WithValue(withoutSessions{r.Context()}, sharedBinding{}, sync.OnceValue(func() string {
		c := NewContext(r, w)
		return c.GetFormBindingID()
	}))
	set := (&http.Response{Header: w.Header()}).Cookies()
	cookies := r.Cookies()
	for _, c := range set {
		cookies = slices.DeleteFunc(cookies, func(sent *http.Cookie) bool { return sent.Name == c.Name })
		if c.MaxAge >= 0 && (c.Expires.IsZero() || c.Expires.After(time.Now())) {
			cookies = append(cookies, c)
		}
	}
	return func() *http.Request {
		own := r.Clone(ctx)
		if len(set) > 0 {
			own.Header.Del("Cookie")
			for _, c := range cookies {
				own.AddCookie(c)
			}
		}
		// It keeps its sessions in its context, so a copy made of it later, or
		// code given only the context, has the same ones.
		sessions.GetRegistry(own)
		return own
	}
}

// withoutSessions is a request's context without the sessions the sessions
// library keeps there, under a key it doesn't export.
type withoutSessions struct{ context.Context }

func (c withoutSessions) Value(key any) any {
	value := c.Context.Value(key)
	if _, ok := value.(*sessions.Registry); ok {
		return nil
	}
	return value
}

// DestroyAnonSession expires the browser's anonymous ID; the next request
// that needs one is given another.
func (c *Context) DestroyAnonSession() {
	cfg := c.Config()
	replaceCookie(c.Writer, sessions.NewCookie(cfg.AnonCookieName(), "", cfg.CookieOptions(c.Request, -1)))
}

// DestroyCSRFToken expires the browser's CSRF token and the form binding kept
// with it; the next request is issued new ones.
func (c *Context) DestroyCSRFToken() {
	// Deleting client-controlled state must not require decoding it first. The
	// cookie may be corrupt or signed with a key from an older deployment.
	// It is deleted with the path and domain the CSRF middleware set it with,
	// in place of the cookie the middleware may have set in this response.
	cfg := c.Config()
	replaceCookie(c.Writer, sessions.NewCookie(cfg.CSRFCookieName(), "", cfg.CookieOptions(c.Request, -1)))
}

// replaceCookie sets cookie on the response in place of any Set-Cookie for
// the same name already there: a browser sent two for one cookie in one
// response may keep either.
func replaceCookie(w http.ResponseWriter, cookie *http.Cookie) {
	dropCookie(w, cookie.Name)
	http.SetCookie(w, cookie)
}

// dropCookie removes the Set-Cookie lines for name from the response.
func dropCookie(w http.ResponseWriter, name string) {
	h := w.Header()
	prefix := name + "="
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
}
