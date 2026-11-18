package widget

import (
	"reflect"
	"sync"

	"github.com/goiridium/iridium/internal/registry"
)

var widgetResolverTypes registry.Registrations
var widgetContextFactoryOnce sync.Once

func registerWidgetResolverOnce[T any](register func()) {
	widgetResolverTypes.Do(reflect.TypeFor[T](), register)
}
