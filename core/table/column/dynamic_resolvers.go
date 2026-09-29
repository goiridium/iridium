package column

import (
	"reflect"

	"github.com/iridiumgo/iridium/bootstrap"
)

var columnResolverTypes bootstrap.Registrations

func registerColumnResolverOnce[T any](register func()) {
	columnResolverTypes.Do(reflect.TypeFor[T](), register)
}
