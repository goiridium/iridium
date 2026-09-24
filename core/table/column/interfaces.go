package column

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"net/http"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/driver"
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

type IColumnConcrete[T core.Model] interface {
	IColumn[T]
	Resolve(ctx *ctxDriver.TableCell[T]) IColumnInstance[T]
}

type IColumn[T core.Model] interface {
	GetKey() string
	GetRelationshipName() string
	GetStateCallback() func(string, *ctxDriver.TableCell[T]) string
	GetLabel() string
	GetTooltip() string
	IsSortable() bool
	IsSearchable() bool
	IsToggleable() bool
	IsHiddenByDefault() bool
	IsResizable() bool
	GetMaxTextWidth() int
	IsNumeric() bool
	GetWidth() string
	GetAttributes() templ.Attributes
}
