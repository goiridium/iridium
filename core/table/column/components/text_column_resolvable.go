package components

import "github.com/iridiumgo/iridium/core/table/column"

type TextColumnResolvable[T any] struct {
	column.ColumnResolvable[T, string]
}
