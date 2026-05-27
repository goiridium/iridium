package column

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/driver"
)

type IColumnInstance[T core.Model] interface {
	IColumn[T]
	Component() templ.Component
}

type IColumnConcrete[T core.Model] interface {
	IColumn[T]
	Resolve(ctx *ctxDriver.TableCell[T]) IColumnInstance[T]
}

type IColumn[T core.Model] interface {
	driver.IDriverColumn[T]

	GetKey() string
	GetLabel() string
	IsSortable() bool
	IsSearchable() bool
	IsToggleable() bool
	IsHiddenByDefault() bool
	IsResizeable() bool
	GetWidth() string
	GetAttributes() templ.Attributes
}
