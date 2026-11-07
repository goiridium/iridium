package context

import (
	"errors"
	"strconv"
	"time"

	"github.com/iridiumgo/iridium/bootstrap/auth"
	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/auth/throttle"
	"github.com/iridiumgo/iridium/core/auth/user"
)

// ErrNoPendingSignIn means no sign-in in this browser is waiting for a second
// factor: none was begun, it expired, or it was completed.
var ErrNoPendingSignIn = errors.New("no sign-in is waiting for a second factor")

// TwoFactorTimeout is how long a sign-in waits for its second factor after the
// password was checked.
const TwoFactorTimeout = 5 * time.Minute

const (
	pendingUserKey    = "two_factor_user_id"
	pendingExpiresKey = "two_factor_expires_at"
)

// BeginTwoFactor records in this browser's session that u gave the right
// password and must now give a second factor. It does not sign u in: the
// session holds no user_id, so RequireUserAccount still refuses it, until
// CompleteTwoFactor succeeds within TwoFactorTimeout.
func (c *Context) BeginTwoFactor(u user.IUser) error {
	if user.IsNil(u) || u.GetID() == 0 {
		return errors.New("no account to sign in")
	}
	return c.replaceSession(map[any]any{
		pendingUserKey:    u.GetID(),
		pendingExpiresKey: time.Now().Add(TwoFactorTimeout).Unix(),
	}, int(TwoFactorTimeout/time.Second))
}

// PendingTwoFactorUser returns the account whose sign-in in this browser is
// waiting for a second factor, or ErrNoPendingSignIn.
func (c *Context) PendingTwoFactorUser() (user.IUser, error) {
	if c == nil || c.Request == nil || auth.Store == nil {
		return nil, ErrNoPendingSignIn
	}
	session, err := auth.Store.Get(c.Request, config.Config.SessionCookieName())
	if err != nil || session == nil {
		return nil, ErrNoPendingSignIn
	}
	id, ok := user.SessionUserID(session.Values[pendingUserKey])
	if !ok || id == 0 {
		return nil, ErrNoPendingSignIn
	}
	expires, ok := session.Values[pendingExpiresKey].(int64)
	if !ok || time.Now().Unix() > expires {
		return nil, ErrNoPendingSignIn
	}
	if user.UserFactory == nil {
		return nil, user.ErrNoUserType
	}
	factory := user.UserFactory()
	if user.IsNil(factory) {
		return nil, user.ErrNoUserType
	}
	u, err := factory.GetByID(id)
	if err != nil || user.IsNil(u) || u.GetID() != id {
		return nil, ErrNoPendingSignIn
	}
	return u, nil
}

// CompleteTwoFactor checks the second factor of the sign-in waiting in this
// browser with verify and, when verify reports true, signs the account in
// (StartUserSession). It answers ErrNoPendingSignIn when nothing is waiting,
// ErrInvalidCredentials when verify reports false, and ErrTooManyAttempts once
// the account has had config LoginThrottle.MaxSecondFactorFailures wrong codes
// within its Window, before verify runs. An error from verify is returned as
// it is and not counted.
func (c *Context) CompleteTwoFactor(verify func(u user.IUser) (bool, error)) (user.IUser, error) {
	u, err := c.PendingTwoFactorUser()
	if err != nil {
		return nil, err
	}
	allowed, done := beginSecondFactor(u)
	if !allowed {
		return nil, ErrTooManyAttempts
	}
	ok, err := verify(u)
	switch {
	case err != nil:
		done(throttle.Neither)
		return nil, err
	case !ok:
		done(throttle.Failed)
		return nil, ErrInvalidCredentials
	}
	done(throttle.Succeeded)
	return u, c.StartUserSession(u)
}

// beginSecondFactor reserves a second-factor check for u against the
// per-account limit. Like sign-ins, it is not limited in development.
func beginSecondFactor(u user.IUser) (bool, func(throttle.Outcome)) {
	cfg := config.Config
	limits := cfg.GetLoginThrottle()
	if cfg.IsDevelopment() || limits.Disabled {
		return true, func(throttle.Outcome) {}
	}
	limiter, _ := loginState()
	return limiter.Begin(
		throttle.Limits{Window: limits.Window, BlockDuration: limits.BlockDuration, MaxEntries: limits.MaxEntries},
		throttle.Key{Name: "second-factor:" + strconv.FormatUint(uint64(u.GetID()), 10), Max: limits.MaxSecondFactorFailures, ClearOnSuccess: true},
	)
}

// AllowPasswordResetRequest reports whether a password reset link may be sent
// for identifier to the request's client: each request counts against config
// LoginThrottle.MaxResetRequests for the identifier and MaxFailuresPerAddress
// for the address, whether or not the account exists. It always allows in
// development.
func (c *Context) AllowPasswordResetRequest(identifier string) bool {
	cfg := config.Config
	limits := cfg.GetLoginThrottle()
	if cfg.IsDevelopment() || limits.Disabled {
		return true
	}
	limiter, _ := loginState()
	address := ""
	if c != nil && c.Request != nil {
		address = throttle.ClientAddress(c.Request, cfg.TrustedProxies)
	}
	ok, done := limiter.Begin(
		throttle.Limits{Window: limits.Window, BlockDuration: limits.BlockDuration, MaxEntries: limits.MaxEntries},
		throttle.Key{Name: "reset:" + identifierKey(identifier), Max: limits.MaxResetRequests},
		throttle.Key{Name: "reset-address:" + address, Max: limits.MaxFailuresPerAddress},
	)
	if ok {
		done(throttle.Failed)
	}
	return ok
}
