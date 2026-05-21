package filter

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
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

// ITableFilterResolvable is implemented by every filter's resolvable form. A
// table holds resolvables and resolves each into a concrete ITableFilter per
// request (see TableDefinition.ResolveFilters), so filter properties — labels,
// options, visibility, defaults — can be driven by per-request callbacks.
type ITableFilterResolvable[T core.Model] interface {
	GetKey() string
	Resolve(ctx *ctxDriver.Column) ITableFilter[T]
}
