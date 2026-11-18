package formwidget

import (
	"reflect"

	"github.com/goiridium/iridium/internal/registry"
)

var formWidgetResolverTypes registry.Registrations

func registerFormWidgetResolverOnce[T any](register func()) {
	formWidgetResolverTypes.Do(reflect.TypeFor[T](), register)
}
