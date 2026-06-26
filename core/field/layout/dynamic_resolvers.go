package layout

import (
	"reflect"
	"sync"
)

var layoutResolverTypes sync.Map

func registerLayoutResolverOnce[T any](register func()) {
	t := reflect.TypeFor[T]()
	if _, loaded := layoutResolverTypes.LoadOrStore(t, struct{}{}); loaded {
		return
	}
	register()
}
