package panel

import (
	"reflect"

	"github.com/goiridium/iridium/bootstrap"
)

var pageResolverTypes bootstrap.Registrations

func registerPageResolverOnce[T any](register func()) {
	pageResolverTypes.Do(reflect.TypeFor[T](), register)
}
