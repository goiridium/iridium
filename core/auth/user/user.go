package user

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

// LocaleProvider is an optional capability for user models that persist a
// preferred interface locale. Accounts that do not implement it use the
// application's configured default locale.
type LocaleProvider interface {
	GetLocale() string
}
