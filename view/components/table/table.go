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
	Columns []core.Column
	Data    database.ListQueryResult
	Slug    string
}

func NewBaseTable[T any](slug string, columns []core.Column, data database.ListQueryResult) *BaseTable[T] {
	return &BaseTable[T]{
		Slug:    slug,
		Columns: columns,
		Data:    data,
	}
}

func (t *BaseTable[T]) SetColumns(columns []core.Column) *BaseTable[T] {
	t.Columns = columns
	return t
}

func (t *BaseTable[T]) SetData(data database.ListQueryResult) *BaseTable[T] {
	t.Data = data
	return t
}

func (t *BaseTable[T]) SetSlug(slug string) *BaseTable[T] {
	t.Slug = slug
	return t
}
