package table

import (
	"reflect"
	"sync"
)

var tableWidgetResolverTypes sync.Map

func registerTableWidgetResolverOnce[T any](register func()) {
	t := reflect.TypeFor[T]()
	if _, loaded := tableWidgetResolverTypes.LoadOrStore(t, struct{}{}); loaded {
		return
	}
	register()
}
