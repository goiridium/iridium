package field

import (
	"reflect"

	"github.com/iridiumgo/iridium/bootstrap"
)

var fieldResolverTypes bootstrap.Registrations

func registerFieldResolverOnce[T any](register func()) {
	fieldResolverTypes.Do(reflect.TypeFor[T](), register)
}
