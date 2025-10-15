package filter

import (
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/core/driver"
)

type ITableFilter[T any] interface {
	driver.IDriverFilter[T]
	GetDriverFilter() driver.IDriverFilter[T]
	Component() templ.Component
}
