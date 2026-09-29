package repeater

import (
	"reflect"

	"github.com/iridiumgo/iridium/bootstrap"
)

var repeaterResolverTypes bootstrap.Registrations

func registerRepeaterResolverOnce[T any](register func()) {
	repeaterResolverTypes.Do(reflect.TypeFor[T](), register)
}
