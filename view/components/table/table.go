package table

import (
	"github.com/iridiumgo/iridium/core/table"
)

type Table[T any] struct {
	table.TableInstance[T]
}

func NewTable[T any](u table.TableInstance[T]) *Table[T] {
	return &Table[T]{
		TableInstance: u,
	}
}
