package field

import (
	"reflect"

	"github.com/goiridium/iridium/internal/registry"
)

var fieldResolverTypes registry.Registrations

func registerFieldResolverOnce[T any](register func()) {
	fieldResolverTypes.Do(reflect.TypeFor[T](), register)
}
