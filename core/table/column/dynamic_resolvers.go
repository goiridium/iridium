package column

import (
	"reflect"

	"github.com/goiridium/iridium/internal/registry"
)

var columnResolverTypes registry.Registrations

func registerColumnResolverOnce[T any](register func()) {
	columnResolverTypes.Do(reflect.TypeFor[T](), register)
}
