package components

import (
	"reflect"

	"github.com/goiridium/iridium/internal/registry"
)

var componentResolverTypes registry.Registrations

func registerComponentResolverOnce[T any](register func()) {
	componentResolverTypes.Do(reflect.TypeFor[T](), register)
}
