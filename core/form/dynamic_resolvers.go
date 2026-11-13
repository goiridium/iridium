package form

import (
	"reflect"

	"github.com/goiridium/iridium/internal/registry"
)

var formResolverTypes registry.Registrations

func registerFormResolverOnce[T any](register func()) {
	formResolverTypes.Do(reflect.TypeFor[T](), register)
}
