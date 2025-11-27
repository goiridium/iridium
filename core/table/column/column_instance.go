package column

import "github.com/iridiumgo/iridium/core"

type ColumnInstance[T core.Model] struct {
	ColumConcrete[T]
	ColumnCellConcrete[T]
	ValueStr string
}
