package components

import (
	"reflect"
	"sync"
)

var componentResolverTypes sync.Map

func registerComponentResolverOnce[T any](register func()) {
	t := reflect.TypeFor[T]()
	if _, loaded := componentResolverTypes.LoadOrStore(t, struct{}{}); loaded {
		return
	}
	register()
}
