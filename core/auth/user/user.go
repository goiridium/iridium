package user

type IUser interface {
	GetId() uint
	GetEmail() string
	GetPasswordHash() string
	GetById(id uint) (IUser, error)
	GetByIdentifier(identifier string) (IUser, error)
}
