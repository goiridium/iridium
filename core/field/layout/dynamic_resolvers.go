package layout

import (
	"reflect"

	"github.com/goiridium/iridium/bootstrap"
)

var layoutResolverTypes bootstrap.Registrations

func registerLayoutResolverOnce[T any](register func()) {
	layoutResolverTypes.Do(reflect.TypeFor[T](), register)
}
