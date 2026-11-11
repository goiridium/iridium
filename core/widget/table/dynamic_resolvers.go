package table

import (
	"reflect"

	"github.com/goiridium/iridium/bootstrap"
)

var tableWidgetResolverTypes bootstrap.Registrations

func registerTableWidgetResolverOnce[T any](register func()) {
	tableWidgetResolverTypes.Do(reflect.TypeFor[T](), register)
}
