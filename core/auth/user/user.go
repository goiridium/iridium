package user

type IUser interface {
	GetID() uint
	GetIdentifier() string
	GetPasswordHash() string
	GetByID(id uint) (IUser, error)
	GetByIdentifier(identifier string) (IUser, error)
}

// LocaleProvider is an optional capability for user models that persist a
// preferred interface locale. Accounts that do not implement it use the
// application's configured default locale.
type LocaleProvider interface {
	GetLocale() string
}
