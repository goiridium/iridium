package widgets

import "iridium/core/table"

type TableWidget[T any] struct {
	Table table.ConcreteTable[T]
}
