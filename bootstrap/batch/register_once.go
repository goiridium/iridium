package batch

import (
	"reflect"
	"sync"

	"github.com/iridiumgo/iridium/bootstrap/views/typed"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/blocks"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/field/layout"
	"github.com/iridiumgo/iridium/core/field/layout/repeater"
	"github.com/iridiumgo/iridium/core/field/layout/tabs"
	"github.com/iridiumgo/iridium/core/field/layout/wizard"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/layout/menu"
	"github.com/iridiumgo/iridium/core/page/panel"
	table3 "github.com/iridiumgo/iridium/core/table"
	"github.com/iridiumgo/iridium/core/table/action"
	"github.com/iridiumgo/iridium/core/table/column"
	"github.com/iridiumgo/iridium/core/widget"
	"github.com/iridiumgo/iridium/core/widget/chart"
	form2 "github.com/iridiumgo/iridium/core/widget/form"
	"github.com/iridiumgo/iridium/core/widget/stats"
	"github.com/iridiumgo/iridium/core/widget/table"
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
			components.RegisterSelectResolvers[T]()
			components.RegisterInput[T]()
			components.RegisterRadio[T]()
			components.RegisterTextArea[T]()
			components.RegisterSwitch[T]()
			components.RegisterDateTime[T]()
			components.RegisterRangeResolvers[T]()
			components.RegisterColorResolvers[T]()
			components.RegisterFileUploadResolvers[T]()
			tabs.RegisterTabsResolvers[T]()
			tabs.RegisterTabResolvers[T]()
			components.RegisterCustomResolvers[T]()

			// Blocks
			blocks.RegisterButtonResolvers[T]()

			// Table
			table3.RegisterTableResolvers[T]()
			column.RegisterColumnCellResolvers[T]()

			// Columns

			// Actions
			actions.RegisterActionResolvers[T]()
			action.RegisterGroupedRowActions[T]()

			// Other
			field.RegisterBaseFormFieldLayoutResolvers[T]()
			field.RegisterBaseFormField[T]()
			field.RegisterBaseFieldResolver[T]()
			form.RegisterFormResolver[T]()

			// action.RegisterActionResolvers[T]()

			// Layouts
			layout.RegisterCardResolvers[T]()
			layout.RegisterGridResolvers[T]()
			layout.RegisterFieldSetResolvers[T]()
			repeater.RegisterRepeaterResolvers[T]()
			wizard.RegisterWizardResolvers[T]()

			// Forms
			panel.RegisterPageResolvers[T]()
			// table2.RegisterTablePageResolver[T]()

			// Widgets
			chart.RegisterChartResolvers[T]()
			widget.RegisterWidgetResolvers[T]()
			table.RegisterTableWidgetResolvers[T]()
			form2.RegisterFormWidgetResolvers[T]()
			stats.RegisterStatResolvers()
			stats.RegisterStatsWidgetResolvable()

			// Views
			typed.ColumnViews[T]()
			typed.FilterViews[T]()
			typed.TableViews[T]()
			typed.WidgetViews[T]()

			// Other
			menu.RegisterMenuResolvers()
		},
	)
}
