package table

import (
	"reflect"

	"github.com/iridiumgo/iridium/bootstrap"
)

var tableResolverTypes bootstrap.Registrations

func registerTableResolverOnce[T any](register func()) {
	tableResolverTypes.Do(reflect.TypeFor[T](), register)
}
