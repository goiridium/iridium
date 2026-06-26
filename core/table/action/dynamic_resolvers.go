package action

import (
	"reflect"
	"sync"
)

var groupedActionResolverTypes sync.Map

func registerGroupedActionResolverOnce[T any](register func()) {
	t := reflect.TypeFor[T]()
	if _, loaded := groupedActionResolverTypes.LoadOrStore(t, struct{}{}); loaded {
		return
	}
	register()
}
