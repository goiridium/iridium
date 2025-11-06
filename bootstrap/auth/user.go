package auth

type IUser interface {
	GetId() uint
	GetEmail() string
	GetPasswordHash() string
	GetById(id string) (IUser, error)
	GetByEmail(email string) (IUser, error)
	ComparePassword(password string) bool
}
