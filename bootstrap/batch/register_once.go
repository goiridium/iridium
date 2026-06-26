package batch

import (
	"reflect"
	"sync"

	"github.com/iridiumgo/iridium/bootstrap/views/typed"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/blocks"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/page/panel"
	table3 "github.com/iridiumgo/iridium/core/table"
	"github.com/iridiumgo/iridium/core/table/action"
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

// TODO - continue to move these into dynamic registration
// RegisterUserType
// We need to register all resolvers for our components
// based on what the user provides as the underlying struct for a resource.
func RegisterUserType[T core.Model]() {
	doOnceForType[T](
		func() {
			// Classify the model's shape once so form serialization can skip the
			// per-request reference-cycle check for acyclic models (the common case).
			PrecomputeModelCycleSafety[T]()
			// Fields

			// Blocks
			blocks.RegisterButtonResolvers[T]()

			// Table
			table3.RegisterTableResolvers[T]()

			// Columns

			// Actions
			actions.RegisterActionResolvers[T]()
			action.RegisterGroupedRowActions[T]()
			actions.RegisterMenuResolvers[T]()

			// Other
			form.RegisterFormResolver[T]()

			// action.RegisterActionResolvers[T]()

			// Layouts

			// Forms
			panel.RegisterPageResolvers[T]()
			// table2.RegisterTablePageResolver[T]()

			// Views
			typed.ColumnViews[T]()
			typed.FilterViews[T]()
			typed.TableViews[T]()
			typed.WidgetViews[T]()

		},
	)
}
