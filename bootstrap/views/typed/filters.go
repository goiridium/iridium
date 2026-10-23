package typed

import (
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/table/filter"
)

// FilterViews registers the tab filter view for model T's
// *filter.TabFilterConcrete. A tab filter registers it when it is built, so
// an app doesn't need to call it.
func FilterViews[T core.Model]() {
	filter.RegisterTabFilterView[T]()
}
