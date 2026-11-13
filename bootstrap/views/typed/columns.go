package typed

import (
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/table/column/columns"
)

// ColumnViews registers the views of every column kind for model T: the view
// of each column instance type (*columns.TextColumnInstance[T], ...),
// which renders its cell's. A column registers its own when it is built, so
// an app doesn't need to call it.
func ColumnViews[T core.Model]() {
	columns.RegisterTextColumnResolvers[T]()
	columns.RegisterIconColumnResolvers[T]()
	columns.RegisterBadgeColumnResolvers[T]()
	columns.RegisterImageColumnResolvers[T]()
	columns.RegisterSelectColumnResolvers[T]()
	columns.RegisterCustomColumnResolvers[T]()
}
