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
// framework's context types (ctxaction.Action, ctxpanel.PanelMenu, ctxform.Field,
// ...), all of which embed the base context that implements User(), and with it
// UserAs, which reads the user as the app's own type.
type Provider interface {
	User() (IUser, bool)
}
