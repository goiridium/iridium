package widget

import (
	"reflect"
	"sync"

	"github.com/goiridium/iridium/bootstrap"
)

var widgetResolverTypes bootstrap.Registrations
var widgetContextFactoryOnce sync.Once

func registerWidgetResolverOnce[T any](register func()) {
	widgetResolverTypes.Do(reflect.TypeFor[T](), register)
}
