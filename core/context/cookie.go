package context

import (
	cryptorand "crypto/rand"
	"encoding/binary"
	"errors"
	"net/http"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/sessions"
	"github.com/iridiumgo/iridium/bootstrap/auth"
	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/auth/throttle"
	"github.com/iridiumgo/iridium/core/auth/user"
	"github.com/iridiumgo/iridium/core/context/ctxkeys"
	"github.com/iridiumgo/iridium/core/logger"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrTooManyAttempts    = errors.New("too many login attempts")
)

const (
	maxPasswordLength = 1024
	// bcryptCost is the cost of the hashes HashPassword makes. A check at cost
	// 12 takes about a quarter of a second of one CPU; hashes made at another
	// cost still verify.
	bcryptCost = 12
)

// dummyHash is what a sign-in with no account to check compares against, so
// it costs as much as one with an account. It is built on first use.
var dummyHash = sync.OnceValue(func() []byte {
	h, err := bcrypt.GenerateFromPassword([]byte("iridium-dummy-"+uuid.New().String()), bcryptCost)
	if err != nil {
		panic("failed to initialize auth dummy hash: " + err.Error())
	}
	return h
})

var loginTimebox = func() time.Duration {
	var b [8]byte
	if _, err := cryptorand.Read(b[:]); err != nil {
		return 600 * time.Millisecond
	}
	jitter := time.Duration(binary.LittleEndian.Uint64(b[:]) % uint64(100*time.Millisecond))
	return 500*time.Millisecond + jitter
}

// LoginUser will attempt to login a user a generate the correct session for them based off their credentials.
// It accepts an identifier (username or email as an example) and a password.
// The session lives in a signed, encrypted cookie that expires after
// config SessionMaxAge (8 hours by default); nothing is stored on the server.
//
// Outside development, failed sign-ins are limited per identifier and client
// address (config LoginThrottle): past a limit LoginUser answers
// ErrTooManyAttempts, whether or not the account exists. It answers
// ErrInvalidCredentials for an unknown identifier and a wrong password alike.
// See docs/authentication.md.
//
// LoginUser is CheckCredentials followed by StartUserSession. An app that asks
// for a second factor calls CheckCredentials and BeginTwoFactor instead.
func (c *Context) LoginUser(identifier, password string) (user.IUser, error) {
	u, err := c.CheckCredentials(identifier, password)
	if err != nil {
		return nil, err
	}
	return u, c.StartUserSession(u)
}

// CheckCredentials returns the account identifier names when password is its
// password, without signing anyone in. It is limited, timed and answers like
// LoginUser: ErrInvalidCredentials for an unknown identifier and a wrong
// password alike, ErrTooManyAttempts past a limit.
func (c *Context) CheckCredentials(identifier, password string) (user.IUser, error) {
	return c.LimitSignIn(identifier, func() (user.IUser, error) {
		return c.checkCredentials(identifier, password)
	})
}

// LimitSignIn runs check, an app's own credential check for identifier,
// under the limits and timing CheckCredentials uses: past a config
// LoginThrottle limit it answers ErrTooManyAttempts without running check, an
// ErrInvalidCredentials from check counts as a failure, a nil error as a
// success, and the call takes at least half a second either way. Use it for
// any check that guesses could be sent to, so replacing the password check
// doesn't remove its limits.
func (c *Context) LimitSignIn(identifier string, check func() (user.IUser, error)) (user.IUser, error) {
	start := time.Now()
	box := loginTimebox()
	defer func() {
		if elapsed := time.Since(start); elapsed < box {
			time.Sleep(box - elapsed)
		}
	}()

	allowed, done := beginLogin(c.Request, identifier)
	if !allowed {
		return nil, ErrTooManyAttempts
	}
	u, err := check()
	if err == nil && user.IsNil(u) {
		err = ErrInvalidCredentials
	}
	switch {
	case err == nil:
		done(throttle.Succeeded)
	case errors.Is(err, ErrInvalidCredentials):
		done(throttle.Failed)
	default:
		done(throttle.Neither)
	}
	if err != nil {
		return nil, err
	}
	return u, nil
}

// StartUserSession signs u in on this browser, replacing whatever session it
// had, without checking a password. Call it once you have verified the user
// another way: a passkey, a sign-in link, a second factor, an account just
// created. The session lasts config SessionMaxAge.
func (c *Context) StartUserSession(u user.IUser) error {
	if user.IsNil(u) || u.GetID() == 0 {
		return errors.New("no account to sign in")
	}
	return c.replaceSession(map[any]any{
		"user_id":    u.GetID(),
		"created_at": time.Now().Unix(),
		"expires_at": time.Now().Add(time.Duration(config.Config.GetSessionMaxAge()) * time.Second).Unix(),
	}, config.Config.GetSessionMaxAge())
}

// replaceSession writes a new session holding values, so nothing from the
// previous one (a form binding, a pending sign-in) carries over, and rotates
// the anonymous ID and the CSRF token.
func (c *Context) replaceSession(values map[any]any, maxAge int) error {
	// Replace the auth cookie with a blank session. Expiring and then replacing
	// the same cookie in one response is ambiguous across browsers.
	c.DestroyAnonSession()
	c.DestroyCSRFToken()

	session := sessions.NewSession(auth.Store, config.Config.SessionCookieName())
	for k, v := range values {
		session.Values[k] = v
	}
	session.Options = config.Config.CookieOptions(c.Request, maxAge)
	return session.Save(c.Request, c.Writer)
}

// checkCredentials returns the account identifier names when password is its
// password, and ErrInvalidCredentials otherwise. Every path compares one
// hash, taking its turn among the concurrent checks, so an unknown identifier
// costs and waits as long as a known one.
func (c *Context) checkCredentials(identifier, password string) (user.IUser, error) {
	// Guard against bcrypt truncation DoS
	if len(password) > maxPasswordLength {
		if _, err := c.passwordMatches(dummyHash(), "wrong"); err != nil {
			return nil, err
		}
		return nil, ErrInvalidCredentials
	}

	if user.UserFactory == nil {
		return nil, user.ErrNoUserType
	}
	userType := user.UserFactory()
	if user.IsNil(userType) {
		return nil, user.ErrNoUserType
	}
	u, err := userType.GetByIdentifier(identifier)
	// A lookup that finds nothing without saying so (a nil *User) is an
	// unknown identifier, like an error.
	if err != nil || user.IsNil(u) {
		if _, err := c.passwordMatches(dummyHash(), "wrong"); err != nil {
			return nil, err
		}
		return nil, ErrInvalidCredentials
	}

	matches, err := c.passwordMatches([]byte(u.GetPasswordHash()), password)
	if err != nil {
		return nil, err
	}
	if !matches {
		return nil, ErrInvalidCredentials
	}
	_ = c.withPasswordCheck(func() { rehashPassword(u, password) })
	return u, nil
}

// passwordMatches compares password with hash once a password check may run.
func (c *Context) passwordMatches(hash []byte, password string) (bool, error) {
	var matches bool
	err := c.withPasswordCheck(func() {
		matches = compareHashAndPassword(hash, []byte(password)) == nil
	})
	return matches, err
}

func ComparePassword(hashedPassword, plainPassword string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(plainPassword)) == nil
}

// HashPassword hashes a password for storing, with bcrypt at cost 12.
func HashPassword(password string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	return string(b), err
}

// rehashPassword stores a new hash of the password that just signed in when
// the stored one was made at another cost and the user model can store one
// (user.PasswordHashUpdater). A check against an older, costlier hash takes
// longer than one against an unknown account, so until it is replaced the
// sign-in's timing can show that the account exists.
func rehashPassword(u user.IUser, password string) {
	updater, ok := u.(user.PasswordHashUpdater)
	if !ok {
		return
	}
	if cost, err := bcrypt.Cost([]byte(u.GetPasswordHash())); err != nil || cost == bcryptCost {
		return
	}
	hash, err := HashPassword(password)
	if err == nil {
		err = updater.UpdatePasswordHash(hash)
	}
	if err != nil {
		logger.Error("Unable to store the new hash of a password: %v", err)
	}
}

// LogoutUser logs out an authenticated user by clearing the session cookie in
// this browser. Sessions are not stored on the server, so this does not revoke
// a copy of the cookie taken earlier: it keeps working until it expires. A
// shorter SessionMaxAge limits that; rotating AppKey signs every user out.
// See docs/sessions.md.
func (a *Context) LogoutUser() error {
	session, err := auth.Store.Get(a.Request, config.Config.SessionCookieName())
	if err != nil {
		return err
	}

	session.Values = make(map[any]any)
	session.Options = config.Config.CookieOptions(a.Request, -1)
	err = session.Save(a.Request, a.Writer)
	if err != nil {
		return err
	}

	// Rotate the CSRF token on the next request.
	a.DestroyCSRFToken()

	a.AppendHXTrigger("ClearHTMXSession", nil)
	a.HardRedirect("/login")
	return nil
}

// GetAnonSession returns the anonymous session ID (UUID/Random String).
// If one does not exist, it creates it and sets the cookie on the response.
// This is NOT meant to be secure. This is just an id associated with any client
// that connects to an Iridium panel which is not authenticated so we can identify it
// to send SSE notifications to. An auth panel identifies clients by their user_id and has no need for this.
func (a *Context) GetAnonSession() string {
	if cookie, err := a.Request.Cookie(config.Config.AnonCookieName()); err == nil && cookie.Value != "" {
		return cookie.Value
	}

	newID := uuid.New().String()
	http.SetCookie(a.Writer, sessions.NewCookie(config.Config.AnonCookieName(), newID,
		config.Config.CookieOptions(a.Request, config.Config.GetAnonCookieMaxAge())))
	return newID
}

// GetFormBindingID returns a stable random identifier stored in the protected
// session. Form checkpoints bind to this value so a CSRF-token rotation does
// not invalidate an otherwise valid draft, while login/logout transitions get
// a fresh session value.
func (a *Context) GetFormBindingID() string {
	if a == nil || a.Request == nil || a.Writer == nil || auth.Store == nil {
		return ""
	}
	session, err := auth.Store.Get(a.Request, config.Config.SessionCookieName())
	if err != nil || session == nil {
		// A browser may retain a session cookie signed by an older application
		// instance or key. Replace it with a fresh anonymous session so public
		// forms can render and establish a new form-state binding.
		session = sessions.NewSession(auth.Store, config.Config.SessionCookieName())
	}
	if existing, ok := session.Values[ctxkeys.FormBindingID].(string); ok && existing != "" {
		return existing
	}
	bindingID := uuid.NewString()
	session.Values[ctxkeys.FormBindingID] = bindingID
	if config.Config != nil {
		maxAge := config.Config.GetSessionMaxAge()
		if _, authenticated := session.Values["user_id"]; !authenticated {
			maxAge = config.Config.GetAnonCookieMaxAge()
		}
		session.Options = config.Config.CookieOptions(a.Request, maxAge)
	}
	if err := session.Save(a.Request, a.Writer); err != nil {
		return ""
	}
	return bindingID
}

func (c *Context) DestroyAnonSession() {
	http.SetCookie(c.Writer, sessions.NewCookie(config.Config.AnonCookieName(), "", config.Config.CookieOptions(c.Request, -1)))
}

func (c *Context) DestroyCSRFToken() {
	// Deleting client-controlled state must not require decoding it first. The
	// cookie may be corrupt or signed with a key from an older deployment.
	// It is deleted with the path and domain the CSRF middleware set it with.
	http.SetCookie(c.Writer, sessions.NewCookie(config.Config.CSRFCookieName(), "", config.Config.CookieOptions(c.Request, -1)))
}
