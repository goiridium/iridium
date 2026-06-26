package wizard

import (
	"reflect"
	"sync"
)

var wizardResolverTypes sync.Map

func registerWizardResolverOnce[T any](register func()) {
	t := reflect.TypeFor[T]()
	if _, loaded := wizardResolverTypes.LoadOrStore(t, struct{}{}); loaded {
		return
	}
	register()
}
