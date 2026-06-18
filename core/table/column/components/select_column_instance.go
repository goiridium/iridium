package components

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core"
	fieldComponents "github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/table/column"
)

type SelectColumnInstance[T core.Model] struct {
	column.ColumnInstance[T]
	Select *fieldComponents.SelectConcrete
}

func (s *SelectColumnInstance[T]) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.SelectColumn, s)
}
