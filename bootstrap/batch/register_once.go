package batch

import (
	"reflect"
	"sync"

	"github.com/iridiumgo/iridium/bootstrap/views/typed"
	"github.com/iridiumgo/iridium/core"
)

type registration int

const (
	userType registration = iota
	tableViews
)

type registerOnceKey struct {
	typ  reflect.Type
	what registration
}

var (
	registerOnceMu     sync.Mutex
	registerOnceByType = map[registerOnceKey]*sync.Once{}
)

func doOnceForType[T core.Model](what registration, fn func()) {
	key := registerOnceKey{typ: reflect.TypeFor[T](), what: what}
	registerOnceMu.Lock()
	o := registerOnceByType[key]
	if o == nil {
		o = &sync.Once{}
		registerOnceByType[key] = o
	}
	registerOnceMu.Unlock()
	o.Do(fn)
}

// RegisterUserType runs the checks every model gets once at startup. The
// generated alias file of each model calls it from init.
func RegisterUserType[T core.Model]() {
	doOnceForType[T](userType,
		func() {
			// Classify the model's shape once so form serialization can skip the
			// per-request reference-cycle check for acyclic models (the common case).
			PrecomputeModelCycleSafety[T]()
		},
	)
}

// RegisterTableViews registers the views a table of T renders through: its
// columns, its tab filter, the table and a table widget. NewTablePage and the
// generated Table and TableWidget helpers call it; an app calls it at startup
// only for a table widget built from table.NewTable, for a model without a
// table page.
//
// Registering them only for models that build a table keeps every other
// model from compiling and linking a copy of the table views for its type.
func RegisterTableViews[T core.Model]() {
	doOnceForType[T](tableViews,
		func() {
			typed.ColumnViews[T]()
			typed.FilterViews[T]()
			typed.TableViews[T]()
			typed.TableWidgetViews[T]()
		},
	)
}
