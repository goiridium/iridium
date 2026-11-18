package blocks

import (
	"reflect"

	"github.com/goiridium/iridium/internal/registry"
)

var buttonResolverTypes registry.Registrations

func registerButtonResolverOnce[T any](register func()) {
	buttonResolverTypes.Do(reflect.TypeFor[T](), register)
}
