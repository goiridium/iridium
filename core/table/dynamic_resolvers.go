package table

import (
	"reflect"

	"github.com/goiridium/iridium/bootstrap"
)

var tableResolverTypes bootstrap.Registrations

func registerTableResolverOnce[T any](register func()) {
	tableResolverTypes.Do(reflect.TypeFor[T](), register)
}
