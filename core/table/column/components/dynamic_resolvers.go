package components

import (
	"reflect"
	"sync"
)

var tableColumnResolverTypes sync.Map

func registerTableColumnResolverOnce[T any](register func()) {
	t := reflect.TypeFor[T]()
	if _, loaded := tableColumnResolverTypes.LoadOrStore(t, struct{}{}); loaded {
		return
	}
	register()
}
