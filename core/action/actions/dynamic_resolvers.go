package actions

import (
	"reflect"

	"github.com/goiridium/iridium/internal/registry"
)

var actionResolverTypes registry.Registrations

func registerActionResolverOnce[T any](register func()) {
	actionResolverTypes.Do(reflect.TypeFor[T](), register)
}
