package table

import (
	"reflect"
	"sync"
)

var tableResolverTypes sync.Map

func registerTableResolverOnce[T any](register func()) {
	t := reflect.TypeFor[T]()
	if _, loaded := tableResolverTypes.LoadOrStore(t, struct{}{}); loaded {
		return
	}
	register()
}
