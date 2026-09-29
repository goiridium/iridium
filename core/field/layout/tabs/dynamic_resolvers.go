package tabs

import (
	"reflect"

	"github.com/iridiumgo/iridium/bootstrap"
)

var tabResolverTypes bootstrap.Registrations

func registerTabResolverOnce[T any](register func()) {
	tabResolverTypes.Do(reflect.TypeFor[T](), register)
}
