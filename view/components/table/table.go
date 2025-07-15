package table

import (
	"github.com/a-h/templ"
	"iridium/core"
	"iridium/core/driver/database"
)

type Table interface {
	Component() templ.Component
}

type BaseTable[T any] struct {
	Resource core.Resource[T]
	Table    core.Table[T]
	Data     database.ListQueryResult
}

func NewBaseTable[T any](resource core.Resource[T], table core.Table[T], data database.ListQueryResult) *BaseTable[T] {
	return &BaseTable[T]{
		Resource: resource,
		Table:    table,
		Data:     data,
	}
}
