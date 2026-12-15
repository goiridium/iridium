package user

import (
	"context"
	"reflect"
	"strconv"

	"github.com/goiridium/iridium/core/enum"
)

// IUser is a user as Iridium knows one: by ID. An app's user model implements
// it, and the optional interfaces below for what else Iridium can do with its
// users. Who is signed in is the app's guard's to say (package guard).
type IUser interface {
	// GetID is the user's ID as text: an integer key's digits (FormatID), a
	// UUID, an identity provider's subject. It is "" for a user that isn't
	// saved, which is never a signed-in user.
	GetID() string
}

// Provider finds the app's users for Iridium's own sign-in (sessionguard): by
// the ID a session keeps, and by what a user signs in with (an email
// address, a username). Each runs in ctx, the request's context, and returns
// nil and no error when there is no such user (map GORM's ErrRecordNotFound
// to that). An error from FindByID answers the request with 500; one from
// FindByIdentifier is logged, and the sign-in refused as for an unknown
// identifier.
type Provider interface {
	FindByID(ctx context.Context, id string) (IUser, error)
	FindByIdentifier(ctx context.Context, identifier string) (IUser, error)
}

// WithPassword is a user who signs in with a password on Iridium's login
// page: GetPasswordHash is the hash of it (ctxbase.HashPassword makes one). A
// user without one can't sign in with a password.
type WithPassword interface {
	GetPasswordHash() string
}

// PasswordHashUpdater is a Provider that can store a user's new password
// hash. After a sign-in whose hash was made at another bcrypt cost than
// ctxbase.HashPassword's, Iridium hashes the password again and passes the
// new hash to UpdatePasswordHash; a failure is logged and the sign-in still
// succeeds. Until then, a sign-in's timing can show that the account exists:
// checking a costlier hash takes longer than refusing an unknown one.
type PasswordHashUpdater interface {
	UpdatePasswordHash(ctx context.Context, u IUser, hash string) error
}

// integerKey is the integer types a model's key can have.
type integerKey interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 | ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64
}

// FormatID is an integer key as GetID returns it: its decimal digits, or ""
// for zero, the key of a model that isn't saved.
func FormatID[K integerKey](id K) string {
	switch {
	case id == 0:
		return ""
	case id < 0:
		return strconv.FormatInt(int64(id), 10)
	}
	return strconv.FormatUint(uint64(id), 10)
}

// IsNil reports whether u is no user: nil, or a typed nil (a nil *User a
// lookup returned without an error).
func IsNil(u IUser) bool {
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

// LocaleProvider is an optional capability for user models that persist a
// preferred interface locale. Accounts that do not implement it use the
// application's configured default locale.
type LocaleProvider interface {
	GetLocale() string
}

// NotificationPositionProvider is an optional capability for user models that
// store where their user wants toasts. Toasts sent to the user without a
// position of their own appear there, and so do the toasts the browser shows
// itself on the user's pages (request errors, a lost connection, copied
// values). An empty or unknown position means the app's NotificationPosition.
// After the stored position changes, notification.SyncDefaultPosition moves
// the default on pages the user already has open.
type NotificationPositionProvider interface {
	GetNotificationPosition() enum.NotificationPosition
}
