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

func loginTimebox() time.Duration {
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
func (c *Context) LoginUser(identifier, password string) (user.IUser, error) {
	start := time.Now()
	box := loginTimebox()
	defer func() {
		if elapsed := time.Since(start); elapsed < box {
			time.Sleep(box - elapsed)
		}
	}()

	// Guard against bcrypt truncation DoS
	if len(password) > maxPasswordLength {
		_ = bcrypt.CompareHashAndPassword(dummyHash(), []byte("wrong"))
		return nil, ErrInvalidCredentials
	}

	userType := user.UserFactory()
	if userType == nil {
		return nil, errors.New("user factory not configured")
	}
	user, err := userType.GetByIdentifier(identifier)
	if err != nil || user == nil {
		_ = bcrypt.CompareHashAndPassword(dummyHash(), []byte("wrong"))
		return nil, ErrInvalidCredentials
	}

	if !ComparePassword(user.GetPasswordHash(), password) {
		return nil, ErrInvalidCredentials
	}
	rehashPassword(user, password)

	// Replace the auth cookie with a blank session. Expiring and then replacing
	// the same cookie in one response is ambiguous across browsers.
	c.DestroyAnonSession()
	c.DestroyCSRFToken()

	session := sessions.NewSession(auth.Store, ctxkeys.AuthSessionID)
	session.Values["user_id"] = user.GetID()
	session.Values["created_at"] = time.Now().Unix()
	session.Values["expires_at"] = time.Now().Add(time.Duration(config.Config.GetSessionMaxAge()) * time.Second).Unix()
	session.Options = config.Config.CookieOptions(c.Request, config.Config.GetSessionMaxAge())
	err = session.Save(c.Request, c.Writer)
	return user, err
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
	session, err := auth.Store.Get(a.Request, ctxkeys.AuthSessionID)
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
	a.HardReload()
	return nil
}

// GetAnonSession returns the anonymous session ID (UUID/Random String).
// If one does not exist, it creates it and sets the cookie on the response.
// This is NOT meant to be secure. This is just an id associated with any client
// that connects to an Iridium panel which is not authenticated so we can identify it
// to send SSE notifications to. An auth panel identifies clients by their user_id and has no need for this.
func (a *Context) GetAnonSession() string {
	if cookie, err := a.Request.Cookie(ctxkeys.AnonSessionID); err == nil && cookie.Value != "" {
		return cookie.Value
	}

	newID := uuid.New().String()
	http.SetCookie(a.Writer, sessions.NewCookie(ctxkeys.AnonSessionID, newID,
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
	session, err := auth.Store.Get(a.Request, ctxkeys.AuthSessionID)
	if err != nil || session == nil {
		// A browser may retain a session cookie signed by an older application
		// instance or key. Replace it with a fresh anonymous session so public
		// forms can render and establish a new form-state binding.
		session = sessions.NewSession(auth.Store, ctxkeys.AuthSessionID)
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
	http.SetCookie(c.Writer, sessions.NewCookie(ctxkeys.AnonSessionID, "", config.Config.CookieOptions(c.Request, -1)))
}

func (c *Context) DestroyCSRFToken() {
	// Deleting client-controlled state must not require decoding it first. The
	// cookie may be corrupt or signed with a key from an older deployment.
	// It is deleted with the path and domain the CSRF middleware set it with.
	http.SetCookie(c.Writer, sessions.NewCookie(string(ctxkeys.CSRF), "", config.Config.CookieOptions(c.Request, -1)))
}
