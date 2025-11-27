package column

import "github.com/iridiumgo/iridium/core"

type ColumnInstance[T core.Model, SearchQuery any, SortQuery any] struct {
	ColumConcrete[T, SearchQuery, SortQuery]
	ColumnCellConcrete[T]
	ValueStr string
}
