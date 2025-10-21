package batch

import (
	"reflect"
	"sync"

	"github.com/iridiumgo/iridium/bootstrap/views/typed"
	"github.com/iridiumgo/iridium/core/blocks"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/field/layout"
	"github.com/iridiumgo/iridium/core/field/layout/tabs"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/layout/menu"
	form2 "github.com/iridiumgo/iridium/core/page/form"
	table2 "github.com/iridiumgo/iridium/core/page/table"
	table3 "github.com/iridiumgo/iridium/core/table"
	action2 "github.com/iridiumgo/iridium/core/table/action"
	"github.com/iridiumgo/iridium/core/table/column"
	components2 "github.com/iridiumgo/iridium/core/table/column/components"
	"github.com/iridiumgo/iridium/core/widget"
	"github.com/iridiumgo/iridium/core/widget/chart"
	"github.com/iridiumgo/iridium/core/widget/stats"
	"github.com/iridiumgo/iridium/core/widget/table"
)

var (
	registerOnceMu     sync.Mutex
	registerOnceByType = map[reflect.Type]*sync.Once{}
)

func doOnceForType[T any](fn func()) {
	t := reflect.TypeOf((*T)(nil)).Elem()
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
func RegisterUserType[T any]() {
	doOnceForType[T](
		func() {
			// Fields
			components.RegisterSelectResolvers[T]()
			components.RegisterInput[T]()
			components.RegisterRadio[T]()
			components.RegisterTextArea[T]()
			components.RegisterSwitch[T]()
			components.RegisterDateTime[T]()
			components.RegisterRangeResolvers[T]()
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
			column.RegisterColumnResolvers[T]()
			components2.RegisterTextColumnResolvers[T]()
			components2.RegisterIconColumnResolvers[T]()
			components2.RegisterBadgeColumnResolvers[T]()
			components2.RegisterImageColumnResolvers[T]()
			components2.RegisterCustomColumnResolvers[T]()

			// Table Actions
			action2.RegisterRowActions[T]()
			action2.RegisterBulkActionResolvers[T]()
			action2.RegisterGroupedRowActions[T]()
			action2.RegisterRowContextMenuResolvers[T]()

			// Other
			field.RegisterBaseFormFieldLayoutResolvers[T]()
			field.RegisterBaseFormField[T]()
			field.RegisterBaseFieldResolver[T]()
			form.RegisterFormResolver[T]()
			// action.RegisterActionResolvers[T]()

			// Layouts
			layout.RegisterSectionResolvers[T]()
			layout.RegisterGridResolvers[T]()

			// Forms
			form2.RegisterFormPageResolver[T]()
			table2.RegisterTablePageResolver[T]()

			// Widgets
			chart.RegisterChartResolvers[T]()
			widget.RegisterWidgetResolvers[T]()
			table.RegisterTableWidgetResolvers[T]()
			stats.RegisterStatResolvers()
			stats.RegisterStatsWidgetResolvable()

			// Views
			typed.ColumnViews[T]()
			typed.PageViews[T]()
			typed.FilterViews[T]()
			typed.TableViews[T]()

			// Other
			menu.RegisterMenuResolvers()
		},
	)
}
