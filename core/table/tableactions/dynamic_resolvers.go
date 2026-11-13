package tableactions

import (
	"reflect"

	"github.com/goiridium/iridium/internal/registry"
)

var groupedActionResolverTypes registry.Registrations

func registerGroupedActionResolverOnce[T any](register func()) {
	groupedActionResolverTypes.Do(reflect.TypeFor[T](), register)
}
