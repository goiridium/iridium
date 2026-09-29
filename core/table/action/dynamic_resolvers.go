package action

import (
	"reflect"

	"github.com/iridiumgo/iridium/bootstrap"
)

var groupedActionResolverTypes bootstrap.Registrations

func registerGroupedActionResolverOnce[T any](register func()) {
	groupedActionResolverTypes.Do(reflect.TypeFor[T](), register)
}
