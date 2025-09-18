package batch

import (
	"reflect"
	"sync"

	"github.com/asosick/iridium/bootstrap/typed"
	"github.com/asosick/iridium/core/action"
	"github.com/asosick/iridium/core/field"
	"github.com/asosick/iridium/core/field/components"
	"github.com/asosick/iridium/core/field/layout"
	"github.com/asosick/iridium/core/form"
	form2 "github.com/asosick/iridium/core/page/form"
	table2 "github.com/asosick/iridium/core/page/table"
	"github.com/asosick/iridium/core/widget"
	"github.com/asosick/iridium/core/widget/chart"
	"github.com/asosick/iridium/core/widget/stats"
	"github.com/asosick/iridium/core/widget/table"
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
			components.RegisterButtonResolvers[T]()
			components.RegisterTextArea[T]()
			components.RegisterSwitch[T]()
			components.RegisterDateTime[T]()
			components.RegisterRangeResolvers[T]()

			// Other
			field.RegisterBaseFormFieldLayoutResolvers[T]()
			field.RegisterBaseFormField[T]()
			field.RegisterBaseFieldResolver[T]()
			typed.RegisterTableResolvers[T]()
			form.RegisterFormResolver[T]()
			action.RegisterActionResolvers[T]()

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
		},
	)
}
