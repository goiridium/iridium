package filter

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/driver"
)

type ITableFilter[T core.Model] interface {
	driver.IDriverFilter[T]
	GetDriverFilter() driver.IDriverFilter[T]
	IsPinned() bool
	IsAboveTable() bool
	IsInFilterModal() bool
	IsHidden() bool
	Component() templ.Component
}
