package user

type IUser interface {
	GetID() uint
	GetIdentifier() string
	GetPasswordHash() string
	GetByID(id uint) (IUser, error)
	GetByIdentifier(identifier string) (IUser, error)
}
