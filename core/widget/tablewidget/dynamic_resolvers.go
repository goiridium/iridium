package tablewidget

import (
	"reflect"

	"github.com/goiridium/iridium/internal/registry"
)

var tableWidgetResolverTypes registry.Registrations

func registerTableWidgetResolverOnce[T any](register func()) {
	tableWidgetResolverTypes.Do(reflect.TypeFor[T](), register)
}
