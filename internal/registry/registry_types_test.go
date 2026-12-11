package registry

import (
	"github.com/goiridium/iridium/core/auth/user"
)

type InterfaceA interface {
	A()
}
type InterfaceB interface {
	B()
}

type StructA struct{}

func (*StructA) A() {}

type StructB struct{}

func (*StructB) B() {}

type User struct {
	Id           uint
	Name         string
	Email        string
	PasswordHash string
}

func (u User) GetID() string {
	return user.FormatID(u.Id)
}

func (u User) GetIdentifier() string {
	return u.Email
}

func (u User) GetPasswordHash() string {
	return u.PasswordHash
}

func (u User) GetByID(id string) (user.IUser, error) {
	return u, nil
}

func (u User) GetByIdentifier(email string) (user.IUser, error) {
	return u, nil
}
