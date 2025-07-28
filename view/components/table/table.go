package table

import (
	"iridium/core/driver"
	"iridium/core/resource"
	"iridium/core/table"
)

type BaseTable[T any] struct {
	Resource resource.Resource[T]
	Table    table.Table[T]
	Data     driver.ListQueryResult
}

func NewBaseTable[T any](resource resource.Resource[T], table table.Table[T], data driver.ListQueryResult) *BaseTable[T] {
	return &BaseTable[T]{
		Resource: resource,
		Table:    table,
		Data:     data,
	}
}
