package batch

import (
	"reflect"
	"sync"

	"github.com/iridiumgo/iridium/bootstrap/views/typed"
	"github.com/iridiumgo/iridium/core"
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

func RegisterUserType[T core.Model]() {
	doOnceForType[T](
		func() {
			// Classify the model's shape once so form serialization can skip the
			// per-request reference-cycle check for acyclic models (the common case).
			PrecomputeModelCycleSafety[T]()

			// Views
			typed.ColumnViews[T]()
			typed.FilterViews[T]()
			typed.TableViews[T]()
			typed.WidgetViews[T]()
		},
	)
}
