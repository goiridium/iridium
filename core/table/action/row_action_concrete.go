package action

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/driver"
)

type RowActionConcrete[T any] struct {
	actions.ActionConcrete
	HiddenBool                     bool
	RequiresConfirmationBool       bool
	RequiresConfirmationMessageStr string
	Driver                         driver.IDriver[T]
}

func (rac *RowActionConcrete[T]) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.TableRowAction, rac)
}
