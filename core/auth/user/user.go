package user

import (
	"strconv"

	"github.com/goiridium/iridium/core/enum"
)

type IUser interface {
	// GetID is the user's ID as text: an integer key's digits (FormatID), a
	// UUID, an identity provider's subject. It is "" for a user that isn't
	// saved, which is never a signed-in user.
	GetID() string
	GetIdentifier() string
	GetPasswordHash() string
	// GetByID finds the user whose GetID is id.
	GetByID(id string) (IUser, error)
	GetByIdentifier(identifier string) (IUser, error)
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

// SessionUserID is the user ID a session holds, and whether it holds one.
// Sessions keep the ID as text; one written while IDs were numbers holds a
// uint, int or int64 (gob and json decode it differently), read as its
// digits. A negative number is no ID.
func SessionUserID(v any) (string, bool) {
	switch id := v.(type) {
	case string:
		return id, id != ""
	case uint:
		if id > 0 {
			return FormatID(id), true
		}
	case int:
		if id > 0 {
			return FormatID(id), true
		}
	case int64:
		if id > 0 {
			return FormatID(id), true
		}
	}
	return "", false
}

// PasswordHashUpdater is an optional capability for user models that can
// store a new password hash. After a successful sign-in whose stored hash was
// made at another bcrypt cost than HashPassword's, LoginUser hashes the
// password again and passes the new hash to UpdatePasswordHash. A failure is
// logged and the sign-in still succeeds.
type PasswordHashUpdater interface {
	UpdatePasswordHash(hash string) error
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
