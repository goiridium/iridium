package blocks

import (
	"reflect"
	"sync"
)

var buttonResolverTypes sync.Map

func registerButtonResolverOnce[T any](register func()) {
	t := reflect.TypeFor[T]()
	if _, loaded := buttonResolverTypes.LoadOrStore(t, struct{}{}); loaded {
		return
	}
	register()
}
