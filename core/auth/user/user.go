package user

import "github.com/iridiumgo/iridium/core/enum"

type IUser interface {
	GetID() uint
	GetIdentifier() string
	GetPasswordHash() string
	GetByID(id uint) (IUser, error)
	GetByIdentifier(identifier string) (IUser, error)
}

// SessionUserID coerces a session-stored user_id into a uint. gob and json
// session codecs decode numeric values differently, so uint, int, and int64
// are all accepted; negative values are rejected.
func SessionUserID(v any) (uint, bool) {
	switch id := v.(type) {
	case uint:
		return id, true
	case int:
		if id < 0 {
			return 0, false
		}
		return uint(id), true
	case int64:
		if id < 0 {
			return 0, false
		}
		return uint(id), true
	}
	return 0, false
}

// PasswordHashUpdater is an optional capability for user models that can
// store a new password hash. After a successful sign-in whose stored hash was
// made at another bcrypt cost than HashPassword's, LoginUser hashes the
// password again and passes the new hash to UpdatePasswordHash. A failure is
// logged and the sign-in still succeeds.
type PasswordHashUpdater interface {
	UpdatePasswordHash(hash string) error
}

// TwoFactorUser is an optional capability for user models that can ask for a
// second factor after the password. The example login page sends an account
// whose TwoFactorEnabled is true to its two-factor page instead of signing it
// in (see context.BeginTwoFactor).
type TwoFactorUser interface {
	TwoFactorEnabled() bool
}

// TOTPUser is an optional capability for user models with an authenticator
// app secret (base32, as made by totp.GenerateSecret). The example two-factor
// page checks codes against it unless the app gives the page its own check.
type TOTPUser interface {
	GetTOTPSecret() string
}

// TOTPCounterStore is an optional capability for TOTPUser models that store
// the counter of the last authenticator code they accepted. The example
// two-factor page then refuses a code at or below it, across restarts and
// instances; without it the page remembers in memory, per process.
type TOTPCounterStore interface {
	LastTOTPCounter() uint64
	SetLastTOTPCounter(counter uint64) error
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
