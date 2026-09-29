package layout

import (
	"reflect"

	"github.com/iridiumgo/iridium/bootstrap"
)

var layoutResolverTypes bootstrap.Registrations

func registerLayoutResolverOnce[T any](register func()) {
	layoutResolverTypes.Do(reflect.TypeFor[T](), register)
}
