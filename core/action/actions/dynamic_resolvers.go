package actions

import (
	"reflect"

	"github.com/iridiumgo/iridium/bootstrap"
)

var actionResolverTypes bootstrap.Registrations

func registerActionResolverOnce[T any](register func()) {
	actionResolverTypes.Do(reflect.TypeFor[T](), register)
}
