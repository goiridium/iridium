package form

import (
	"reflect"

	"github.com/iridiumgo/iridium/bootstrap"
)

var formResolverTypes bootstrap.Registrations

func registerFormResolverOnce[T any](register func()) {
	formResolverTypes.Do(reflect.TypeFor[T](), register)
}
