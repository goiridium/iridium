package column

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"net/http"

	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/driver"
)

// IInlineEditableResolvable is implemented by columns that accept a targeted
// cell update. Implementations own validation, authorization, and rendering.
type IInlineEditableResolvable[T core.Model] interface {
	GetKey() string
	HandleInlineUpdate(w http.ResponseWriter, r *http.Request, modelDriver driver.IDriver[T])
}

type IColumnInstance[T core.Model] interface {
	IColumn[T]
	Component() templ.Component
}

// IColumnCell is a resolved cell as a table row's view renders it. The table
// views take it, not IColumnInstance, so they are the same for every model.
type IColumnCell interface {
	IColumnHeader
	Component() templ.Component
}

type IColumnConcrete[T core.Model] interface {
	IColumn[T]
	Resolve(ctx *ctxdriver.TableCell[T]) IColumnInstance[T]
}

type IColumn[T core.Model] interface {
	IColumnHeader
	GetStateCallback() func(string, *ctxdriver.TableCell[T]) string
}

// IColumnHeader is what a table's views read of a column: the part of IColumn
// that is the same for every model.
type IColumnHeader interface {
	GetKey() string
	GetRelationshipName() string
	GetLabel() string
	GetTooltip() string
	IsSortable() bool
	IsSearchable() bool
	IsToggleable() bool
	IsHiddenByDefault() bool
	IsResizable() bool
	GetMaxTextWidth() int
	IsNumeric() bool
	GetAttributes() templ.Attributes
}
