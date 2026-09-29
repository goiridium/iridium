package blocks

import (
	"reflect"

	"github.com/iridiumgo/iridium/bootstrap"
)

var buttonResolverTypes bootstrap.Registrations

func registerButtonResolverOnce[T any](register func()) {
	buttonResolverTypes.Do(reflect.TypeFor[T](), register)
}
