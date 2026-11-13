package layout

import (
	"reflect"

	"github.com/goiridium/iridium/internal/registry"
)

var layoutResolverTypes registry.Registrations

func registerLayoutResolverOnce[T any](register func()) {
	layoutResolverTypes.Do(reflect.TypeFor[T](), register)
}
