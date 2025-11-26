package action

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/action/actions"
)

type RowActionConcrete[T core.Model] struct {
	actions.ActionConcrete
	HiddenBool bool
}

func (rac *RowActionConcrete[T]) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.TableRowAction, rac)
}
