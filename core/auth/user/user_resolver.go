package user

var (
	UserFactory func() IUser
)

func RegisterType[T IUser]() {
	UserFactory = func() IUser {
		var u T
		return u
	}
}
