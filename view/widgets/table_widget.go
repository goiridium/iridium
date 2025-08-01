package widgets

import "github.com/asosick/iridium/core/table"

type TableWidget[T any] struct {
	Table table.ConcreteTable[T]
}
