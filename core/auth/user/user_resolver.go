package user

import "reflect"

var (
	UserFactory func() IUser
)

func RegisterType[T IUser]() {
	UserFactory = func() IUser {
		var u T
		// Registering a pointer type (RegisterType[*MyUser]()) leaves `var u T`
		// as a nil pointer, which callers would dereference. Instantiate a
		// non-nil value instead so GetByID/GetByIdentifier never run on nil.
		if t := reflect.TypeOf(u); t.Kind() == reflect.Pointer {
			return reflect.New(t.Elem()).Interface().(IUser)
		}
		return u
	}
}

// Provider is anything that can yield the current request's user — notably the
// framework's context types (ctxAction.Action, ctxPanel.PanelMenu, ctxForm.Field,
// ...), all of which embed the base context that implements User().
type Provider interface {
	User() (IUser, bool)
}

// As resolves the current user and type-asserts it to the concrete model.
// It returns (zero, false) if there is no user or if the stored user is not a T.
func As[T IUser](ctx Provider) (T, bool) {
	u, ok := ctx.User()
	if !ok {
		var zero T
		return zero, false
	}
	t, ok := u.(T)
	return t, ok
}
