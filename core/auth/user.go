package auth

type IUser interface {
	GetId() uint
	GetSession() string
}

type User struct {
	Id      uint
	Session string
	Role    string
}

func (u *User) GetId() uint {
	return u.Id
}

func (u *User) GetSession() string {
	return u.Session
}
