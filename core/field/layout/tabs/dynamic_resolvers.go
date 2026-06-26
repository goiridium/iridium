package tabs

import (
	"reflect"
	"sync"
)

var tabResolverTypes sync.Map

func registerTabResolverOnce[T any](register func()) {
	t := reflect.TypeFor[T]()
	if _, loaded := tabResolverTypes.LoadOrStore(t, struct{}{}); loaded {
		return
	}
	register()
}
