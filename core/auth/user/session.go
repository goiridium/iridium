package user

import (
	"errors"
	"reflect"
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
	// ErrUserNotFound means the session's user no longer exists: the lookup
	// returned no user, or a user with another ID.
	ErrUserNotFound = errors.New("session user not found")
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
	// Zero is a model's unsaved ID, never a signed-in user's.
	id, ok := SessionUserID(values["user_id"])
	if !ok || id == 0 {
		return nil, ErrNoSessionUser
	}
	if UserFactory == nil {
		return nil, ErrNoUserType
	}
	userType := UserFactory()
	if userType == nil {
		return nil, ErrNoUserType
	}
	u, err := userType.GetByID(id)
	if err != nil {
		return nil, err
	}
	// A lookup that finds nothing without saying so (GORM's Find, a nil
	// pointer, a zero value) must not count as a signed-in user.
	if isNilUser(u) || u.GetID() != id {
		return nil, ErrUserNotFound
	}
	return u, nil
}

// IsNil reports whether u is no user: nil, or a typed nil (a nil *User a
// lookup returned without an error).
func IsNil(u IUser) bool {
	return isNilUser(u)
}

func isNilUser(u IUser) bool {
	if u == nil {
		return true
	}
	v := reflect.ValueOf(u)
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface, reflect.Map, reflect.Slice:
		return v.IsNil()
	}
	return false
}
