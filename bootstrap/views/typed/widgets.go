package typed

import "github.com/iridiumgo/iridium/core"

// WidgetViews registered the table and form widget views for model T. They
// are the same for every model and register once with the default views, so
// it registers nothing.
func WidgetViews[T core.Model]() {}
