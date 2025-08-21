package widgets

import (
	"github.com/asosick/iridium/core/widget/resolvable"
)

type TableWidget[T any] struct {
	resolvable.TableWidgetInstance[T]
}

func NewTableWidget[T any](u resolvable.TableWidgetInstance[T]) *TableWidget[T] {
	return &TableWidget[T]{
		TableWidgetInstance: u,
	}
}
