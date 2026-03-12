package user

type IUser interface {
	GetId() uint
	GetEmail() string
	GetPasswordHash() string
	GetById(id uint) (IUser, error)
	GetByEmail(email string) (IUser, error)
}
