package batch

import (
	"reflect"
	"sync"

	"github.com/goiridium/iridium/core"
)

var (
	registerOnceMu     sync.Mutex
	registerOnceByType = map[reflect.Type]*sync.Once{}
)

func doOnceForType[T core.Model](fn func()) {
	t := reflect.TypeFor[T]()
	registerOnceMu.Lock()
	o := registerOnceByType[t]
	if o == nil {
		o = &sync.Once{}
		registerOnceByType[t] = o
	}
	registerOnceMu.Unlock()
	o.Do(fn)
}

// RegisterUserType runs the checks every model gets once at startup. The
// generated alias file of each model calls it from init.
func RegisterUserType[T core.Model]() {
	doOnceForType[T](
		func() {
			// Classify the model's shape once: only a model that can hold itself
			// has its values checked on each request, before they are written as
			// form values.
			PrecomputeModelCycleSafety[T]()
		},
	)
}
