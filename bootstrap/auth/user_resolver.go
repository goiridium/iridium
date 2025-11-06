package auth

// Resolver / Caster globals
var (
	UserResolver func(interface{}) (IUser, bool)
	UserCaster   func(IUser) (interface{}, bool)
	UserFactory  func() IUser
)

// SetUserResolver sets the global resolver and caster for their custom user type
func SetUserResolver[T IUser]() {
	UserResolver = func(val interface{}) (IUser, bool) {
		u, ok := val.(T)
		return u, ok
	}

	UserCaster = func(u IUser) (interface{}, bool) {
		casted, ok := u.(T)
		return casted, ok
	}
	UserFactory = func() IUser {
		var u T
		return u
	}
}
