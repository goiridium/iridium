package typed

import (
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/table/column/components"
)

// ColumnViews registers the views of every column kind for model T: the view
// of each column instance type (*components.TextColumnInstance[T], ...),
// which renders its cell's. A column registers its own when it is built, so
// an app doesn't need to call it.
func ColumnViews[T core.Model]() {
	components.RegisterTextColumnResolvers[T]()
	components.RegisterIconColumnResolvers[T]()
	components.RegisterBadgeColumnResolvers[T]()
	components.RegisterImageColumnResolvers[T]()
	components.RegisterSelectColumnResolvers[T]()
	components.RegisterCustomColumnResolvers[T]()
}
