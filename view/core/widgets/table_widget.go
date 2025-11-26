package widgets

import (
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/widget/table"
)

type TableWidget[T core.Model] struct {
	*table.TableWidgetInstance[T]
}

func NewTableWidget[T core.Model](u *table.TableWidgetInstance[T]) *TableWidget[T] {
	return &TableWidget[T]{
		TableWidgetInstance: u,
	}
}
