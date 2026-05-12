package typed

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/table/filter"
	filterView "github.com/iridiumgo/iridium/view/core/table/filters"
)

// FilterViews registers per-model (non-driver-specific) filter view
// bindings.  Currently a no-op - text / select / switch / time filters
// render through the field-block templates of their underlying form-field
// (see core/blocks/field), so they don't need a typed view registration.
//
// Tab filters DO have a dedicated view but are generic over the driver's
// FilterQuery type, so they're registered through TabFilterViews from
// the driver's RegisterTypesForDriver pipeline rather than here - that's
// what avoids the
//
//	typed -> driver -> bootstrap/batch -> typed
//
// import cycle that broke this previously.
func FilterViews[T core.Model]() {}

// TabFilterViews wires up the typed view for a tab filter parameterized
// over (T, Query).  Called from each driver's
// batch.RegisterTypesForDriver so the driver supplies its FilterQuery
// type - that keeps `typed` from having to import the driver packages.
func TabFilterViews[T core.Model, Query any]() {
	bootstrap.RegisterNamedView[*filter.TabFilterConcrete[T, Query]](
		views.TableTabsFilter, func(u *filter.TabFilterConcrete[T, Query]) (templ.Component, error) {
			return filterView.NewTabFilter(u).Component(), nil
		},
	)
}
