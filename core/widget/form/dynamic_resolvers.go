package form

import (
	"reflect"
	"sync"
)

var formWidgetResolverTypes sync.Map

func registerFormWidgetResolverOnce[T any](register func()) {
	t := reflect.TypeFor[T]()
	if _, loaded := formWidgetResolverTypes.LoadOrStore(t, struct{}{}); loaded {
		return
	}
	register()
}
