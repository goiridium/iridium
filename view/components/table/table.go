package table

import (
	"github.com/a-h/templ"
	"iridium/core/driver/database"
	"iridium/core/resource"
	"iridium/core/table"
)

type Table interface {
	Component() templ.Component
}

type BaseTable[T any] struct {
	Resource resource.Resource[T]
	Table    table.Table[T]
	Data     database.ListQueryResult
}

func NewBaseTable[T any](resource resource.Resource[T], table table.Table[T], data database.ListQueryResult) *BaseTable[T] {
	return &BaseTable[T]{
		Resource: resource,
		Table:    table,
		Data:     data,
	}
}
