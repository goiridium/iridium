package panel

import (
	"reflect"

	"github.com/goiridium/iridium/internal/registry"
)

var pageResolverTypes registry.Registrations

func registerPageResolverOnce[T any](register func()) {
	pageResolverTypes.Do(reflect.TypeFor[T](), register)
}
