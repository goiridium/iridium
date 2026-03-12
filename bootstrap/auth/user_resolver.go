package auth

var (
	UserFactory func() IUser
)

func SetUser[T IUser]() {
	UserFactory = func() IUser {
		var u T
		return u
	}
}
