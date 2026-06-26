package field

import (
	"reflect"
	"sync"
)

var fieldResolverTypes sync.Map

func registerFieldResolverOnce[T any](register func()) {
	t := reflect.TypeFor[T]()
	if _, loaded := fieldResolverTypes.LoadOrStore(t, struct{}{}); loaded {
		return
	}
	register()
}
