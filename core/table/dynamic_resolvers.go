package table

import (
	"reflect"

	"github.com/goiridium/iridium/internal/registry"
)

var tableResolverTypes registry.Registrations

func registerTableResolverOnce[T any](register func()) {
	tableResolverTypes.Do(reflect.TypeFor[T](), register)
}
