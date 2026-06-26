package panel

import (
	"reflect"
	"sync"
)

var pageResolverTypes sync.Map

func registerPageResolverOnce[T any](register func()) {
	t := reflect.TypeFor[T]()
	if _, loaded := pageResolverTypes.LoadOrStore(t, struct{}{}); loaded {
		return
	}
	register()
}
