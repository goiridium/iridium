package form

import (
	"reflect"
	"sync"
)

var formResolverTypes sync.Map

func registerFormResolverOnce[T any](register func()) {
	t := reflect.TypeFor[T]()
	if _, loaded := formResolverTypes.LoadOrStore(t, struct{}{}); loaded {
		return
	}
	register()
}
