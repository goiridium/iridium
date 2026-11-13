package repeater

import (
	"reflect"

	"github.com/goiridium/iridium/internal/registry"
)

var repeaterResolverTypes registry.Registrations

func registerRepeaterResolverOnce[T any](register func()) {
	repeaterResolverTypes.Do(reflect.TypeFor[T](), register)
}
