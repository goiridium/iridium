package column

import (
	"reflect"
	"sync"
)

var columnResolverTypes sync.Map

func registerColumnResolverOnce[T any](register func()) {
	t := reflect.TypeFor[T]()
	if _, loaded := columnResolverTypes.LoadOrStore(t, struct{}{}); loaded {
		return
	}
	register()
}
