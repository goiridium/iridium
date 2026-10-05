package panel

import (
	"reflect"

	"github.com/iridiumgo/iridium/bootstrap"
)

var pageResolverTypes bootstrap.Registrations

func registerPageResolverOnce[T any](register func()) {
	pageResolverTypes.Do(reflect.TypeFor[T](), register)
}
