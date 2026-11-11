package tabs

import (
	"reflect"

	"github.com/goiridium/iridium/bootstrap"
)

var tabResolverTypes bootstrap.Registrations

func registerTabResolverOnce[T any](register func()) {
	tabResolverTypes.Do(reflect.TypeFor[T](), register)
}
