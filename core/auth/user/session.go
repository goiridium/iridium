package user

import (
	"errors"
	"time"
)

var (
	// ErrNoSessionUser means the session does not belong to a signed-in
	// user: it has no user ID or no expiry (an anonymous session), or they
	// are not the values a login stores.
	ErrNoSessionUser = errors.New("session has no signed-in user")
	// ErrSessionExpired means the session's expiry has passed.
	ErrSessionExpired = errors.New("session has expired")
	// ErrNoUserType means no user type is registered (see RegisterType).
	ErrNoUserType = errors.New("no user type registered")
)

// SessionUser returns the user a decoded auth session belongs to. The session
// must hold the user ID and expiry a login stores, the expiry must be after
// now, and the registered user type must find the user. Every way of asking
// who a request's user is goes through this, so a session is either valid
// everywhere or nowhere.
func SessionUser(values map[any]any, now time.Time) (IUser, error) {
	expiresAt, ok := values["expires_at"].(int64)
	if !ok {
		return nil, ErrNoSessionUser
	}
	if expiresAt <= now.Unix() {
		return nil, ErrSessionExpired
	}
	id, ok := SessionUserID(values["user_id"])
	if !ok {
		return nil, ErrNoSessionUser
	}
	if UserFactory == nil {
		return nil, ErrNoUserType
	}
	userType := UserFactory()
	if userType == nil {
		return nil, ErrNoUserType
	}
	return userType.GetByID(id)
}
