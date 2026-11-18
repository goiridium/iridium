package tabs

import (
	"reflect"

	"github.com/goiridium/iridium/internal/registry"
)

var tabResolverTypes registry.Registrations

func registerTabResolverOnce[T any](register func()) {
	tabResolverTypes.Do(reflect.TypeFor[T](), register)
}
