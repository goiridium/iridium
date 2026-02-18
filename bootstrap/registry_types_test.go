package bootstrap

import "github.com/iridiumgo/iridium/bootstrap/auth"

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

func (u User) GetId() uint {
	return u.Id
}

func (u User) GetEmail() string {
	return u.Email
}

func (u User) GetPasswordHash() string {
	return u.PasswordHash
}

func (u User) GetById(id uint) (auth.IUser, error) {
	return u, nil
}

func (u User) GetByEmail(email string) (auth.IUser, error) {
	return u, nil
}
