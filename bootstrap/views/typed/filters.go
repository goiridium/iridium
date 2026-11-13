package typed

import (
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/table/filters"
)

// FilterViews registers the tab filter view for model T's
// *filters.TabFilterConcrete. A tab filter registers it when it is built, so
// an app doesn't need to call it.
func FilterViews[T core.Model]() {
	filters.RegisterTabFilterView[T]()
}
