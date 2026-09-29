package components

import (
	"reflect"

	"github.com/iridiumgo/iridium/bootstrap"
)

var tableColumnResolverTypes bootstrap.Registrations

func registerTableColumnResolverOnce[T any](register func()) {
	tableColumnResolverTypes.Do(reflect.TypeFor[T](), register)
}
