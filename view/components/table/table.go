package table

import (
	"github.com/asosick/iridium/core/driver"
	"github.com/asosick/iridium/core/table"
)

type BaseTable[T any] struct {
	Table table.Table[T]
	Data  driver.ListQueryResult
}

func NewBaseTable[T any](table table.Table[T], data driver.ListQueryResult) *BaseTable[T] {
	return &BaseTable[T]{
		Table: table,
		Data:  data,
	}
}
