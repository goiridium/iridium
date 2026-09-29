package form

import (
	"reflect"

	"github.com/iridiumgo/iridium/bootstrap"
)

var formWidgetResolverTypes bootstrap.Registrations

func registerFormWidgetResolverOnce[T any](register func()) {
	formWidgetResolverTypes.Do(reflect.TypeFor[T](), register)
}
