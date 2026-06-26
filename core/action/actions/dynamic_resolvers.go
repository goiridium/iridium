package actions

import (
	"reflect"
	"sync"
)

var actionResolverTypes sync.Map

func registerActionResolverOnce[T any](register func()) {
	t := reflect.TypeFor[T]()
	if _, loaded := actionResolverTypes.LoadOrStore(t, struct{}{}); loaded {
		return
	}
	register()
}
