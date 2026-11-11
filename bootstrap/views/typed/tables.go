package typed

import "github.com/goiridium/iridium/core"

// TableViews registered the table views for model T. They are the same for
// every model and register once with the default views, so it registers
// nothing.
func TableViews[T core.Model]() {}
