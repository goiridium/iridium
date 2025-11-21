package widgets

import (
	"github.com/iridiumgo/iridium/core/widget/table"
)

type TableWidget[T any] struct {
	*table.TableWidgetInstance[T]
}

func NewTableWidget[T any](u *table.TableWidgetInstance[T]) *TableWidget[T] {
	return &TableWidget[T]{
		TableWidgetInstance: u,
	}
}
