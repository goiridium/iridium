package repeater

import (
	"reflect"
	"sync"
)

var repeaterResolverTypes sync.Map

func registerRepeaterResolverOnce[T any](register func()) {
	t := reflect.TypeFor[T]()
	if _, loaded := repeaterResolverTypes.LoadOrStore(t, struct{}{}); loaded {
		return
	}
	register()
}
