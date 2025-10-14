package action

import (
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
)

type RowActionInstance[T any] struct {
	RowActionConcrete[T]
	AttributesMap templ.Attributes
}

func (rac *RowActionInstance[T]) GetAttributes() templ.Attributes {
	return rac.AttributesMap
}

func (rac *RowActionInstance[T]) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.TableRowAction, rac)
}
