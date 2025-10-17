package action

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/blocks"
)

type RowActionConcrete[T any] struct {
	actions.ActionRoute
	ButtonObj  blocks.ButtonConcrete
	HiddenBool bool
}

func (rac *RowActionConcrete[T]) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.TableRowAction, rac)
}
