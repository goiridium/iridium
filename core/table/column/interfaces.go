package column

import (
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver"
)

type IColumnInstance[T any] interface {
	IColumn[T]
	Component() templ.Component
}

type IColumnConcrete[T any] interface {
	IColumn[T]
	Resolve(ctx *context.TableCellContext[T]) IColumnInstance[T]
}

type IColumn[T any] interface {
	driver.IDriverColumn[T]

	GetKey() string
	GetLabel() string
	GetSortable() bool
	GetSearchable() bool
	GetWidth() string
	GetAttributes() templ.Attributes
}
