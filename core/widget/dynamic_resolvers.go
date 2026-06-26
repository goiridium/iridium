package widget

import (
	"reflect"
	"sync"
)

var widgetResolverTypes sync.Map
var widgetContextFactoryOnce sync.Once

func registerWidgetResolverOnce[T any](register func()) {
	t := reflect.TypeFor[T]()
	if _, loaded := widgetResolverTypes.LoadOrStore(t, struct{}{}); loaded {
		return
	}
	register()
}
