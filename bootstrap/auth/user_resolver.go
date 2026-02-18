package auth

// Resolver / Caster globals
var (
	UserResolver func(any) (IUser, bool)
	UserCaster   func(IUser) (any, bool)
	UserFactory  func() IUser
)

// SetUserResolver sets the global resolver and caster for their custom user type
func SetUserResolver[T IUser]() {
	UserResolver = func(val any) (IUser, bool) {
		u, ok := val.(T)
		return u, ok
	}

	UserCaster = func(u IUser) (any, bool) {
		casted, ok := u.(T)
		return casted, ok
	}
	UserFactory = func() IUser {
		var u T
		return u
	}
}
