package blocks

import (
	"reflect"

	"github.com/goiridium/iridium/bootstrap"
)

var buttonResolverTypes bootstrap.Registrations

func registerButtonResolverOnce[T any](register func()) {
	buttonResolverTypes.Do(reflect.TypeFor[T](), register)
}
