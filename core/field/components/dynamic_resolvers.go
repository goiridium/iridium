package components

import (
	"reflect"

	"github.com/goiridium/iridium/bootstrap"
)

var componentResolverTypes bootstrap.Registrations

func registerComponentResolverOnce[T any](register func()) {
	componentResolverTypes.Do(reflect.TypeFor[T](), register)
}
