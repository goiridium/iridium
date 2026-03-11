package context

import (
	cryptorand "crypto/rand"
	"encoding/binary"
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/sessions"
	"github.com/iridiumgo/iridium/bootstrap/auth"
	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/cache/usercache"
	"github.com/iridiumgo/iridium/core/context/ctxkeys"
	"github.com/iridiumgo/iridium/core/logger"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrTooManyAttempts    = errors.New("too many login attempts")

	dummyHash []byte
)

const (
	maxPasswordLength = 1024
	sessionMaxAge     = 8 * 60 * 60 // 8 hours
	bcryptCost        = 14
)

func init() {
	h, err := bcrypt.GenerateFromPassword(
		[]byte("iridium-dummy-"+uuid.New().String()),
		bcryptCost,
	)
	if err != nil {
		panic("failed to initialize auth dummy hash")
	}
	dummyHash = h
}

func loginTimebox() time.Duration {
	var b [8]byte
	if _, err := cryptorand.Read(b[:]); err != nil {
		return 600 * time.Millisecond
	}
	jitter := time.Duration(binary.LittleEndian.Uint64(b[:]) % uint64(100*time.Millisecond))
	return 500*time.Millisecond + jitter
}
func (c *Context) LoginUser(email, password string) (auth.IUser, error) {
	start := time.Now()
	box := loginTimebox()
	defer func() {
		if elapsed := time.Since(start); elapsed < box {
			time.Sleep(box - elapsed)
		}
	}()

	// Guard against bcrypt truncation DoS
	if len(password) > maxPasswordLength {
		_ = bcrypt.CompareHashAndPassword(dummyHash, []byte("wrong"))
		return nil, ErrInvalidCredentials
	}

	userType := auth.UserFactory()
	user, err := userType.GetByEmail(email)
	if err != nil {
		_ = bcrypt.CompareHashAndPassword(dummyHash, []byte("wrong"))
		return nil, ErrInvalidCredentials
	}

	if !ComparePassword(user.GetPasswordHash(), password) {
		return nil, ErrInvalidCredentials
	}

	// Destroy old session
	old, err := auth.Store.Get(c.Request, ctxkeys.AuthSessionId)
	if err == nil {
		old.Options.MaxAge = -1
		err = old.Save(c.Request, c.Writer)
		if err != nil {
			logger.Error("Error when attempting to clear old session", err)
			return nil, err
		}
	}
	// Destroy anon session if exists
	c.DestroyAnonSession()
	err = c.DestroyCSRFToken()
	if err != nil {
		logger.Error("Error when attempting to clear CSRF token", err)
		return nil, err
	}

	// Create fresh session
	session, err := auth.Store.New(c.Request, ctxkeys.AuthSessionId)
	if err != nil {
		logger.Error("Error when attempting to create new session: ", err)
		return nil, err
	}
	session.Values["user_id"] = user.GetId()
	session.Values["created_at"] = time.Now().Unix()
	session.Values["expires_at"] = time.Now().Add(sessionMaxAge * time.Second).Unix()
	session.Options = &sessions.Options{
		MaxAge:   config.Config.GetSessionMaxAge(),
		HttpOnly: config.Config.GetCookieHttpOnly(),
		Secure:   config.Config.GetCookieSecure(),
		SameSite: config.Config.GetCookieSameSite(),
		Path:     "/",
	}
	err = session.Save(c.Request, c.Writer)
	return user, err
}

func ComparePassword(hashedPassword, plainPassword string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(plainPassword)) == nil
}

func HashPassword(password string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	return string(b), err
}

// LogoutUser logs out an authenticated user.
func (a *Context) LogoutUser() error {
	session, err := auth.Store.Get(a.Request, ctxkeys.AuthSessionId)
	if err != nil {
		return err
	}

	// Invalidate any user caching middleware.
	if uid, ok := session.Values["user_id"]; ok {
		if id, ok := uid.(uint); ok {
			if c, ok := usercache.GetMemoryCache(); ok {
				c.Invalidate(id)
			}
		}
	}

	session.Values = make(map[any]any)
	session.Options.MaxAge = -1
	err = session.Save(a.Request, a.Writer)
	if err != nil {
		return err
	}

	// Rotate CSRF token
	csrfSession, err := auth.Store.Get(a.Request, string(ctxkeys.CSRF))
	if err != nil {
		return err
	}
	csrfSession.Values = make(map[any]any)
	csrfSession.Options.MaxAge = -1
	err = csrfSession.Save(a.Request, a.Writer)
	if err != nil {
		return err
	}

	a.AppendHXTrigger("HX-Trigger", "ClearHTMXSession")
	a.HardReload()
	return nil
}

// GetAnonSession returns the anonymous session ID (UUID/Random String).
// If one does not exist, it creates it and sets the cookie on the response.
// This is NOT meant to be secure. This is just an id associated with any client
// that connects to an Iridium panel which is not authenticated so we can identify it
// to send SSE notifications to. An auth panel identifies clients by their user_id and has no need for this.
func (a *Context) GetAnonSession() string {
	if cookie, err := a.Request.Cookie(ctxkeys.AnonSessionId); err == nil && cookie.Value != "" {
		return cookie.Value
	}

	newId := uuid.New().String()
	// Set a cookie
	http.SetCookie(a.Writer, &http.Cookie{
		Name:     ctxkeys.AnonSessionId,
		Value:    newId,
		MaxAge:   config.Config.GetAnonCookieMaxAge(),
		HttpOnly: config.Config.GetCookieHttpOnly(),
		Secure:   config.Config.GetCookieSecure(),
		SameSite: config.Config.GetCookieSameSite(),
		Path:     "/",
	})

	return newId
}

func (c *Context) DestroyAnonSession() {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     ctxkeys.AnonSessionId,
		Value:    "",
		Path:     "/",
		HttpOnly: config.Config.GetCookieHttpOnly(),
		Secure:   config.Config.GetCookieSecure(),
		SameSite: config.Config.GetCookieSameSite(),
		MaxAge:   -1,
		Expires:  time.Unix(0, 0),
	})
}

func (c *Context) DestroyCSRFToken() error {
	session, err := auth.Store.Get(c.Request, string(ctxkeys.CSRF))
	if err != nil {
		return err
	}

	session.Options.MaxAge = -1
	session.Values = map[any]any{}

	return session.Save(c.Request, c.Writer)
}
