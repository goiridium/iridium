package auth

type IUser interface {
	GetId() uint
	GetEmail() string
	GetPasswordHash() string
}
