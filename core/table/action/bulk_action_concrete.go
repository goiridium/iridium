package action

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/blocks"
)

type BulkActionConcrete[T core.Model] struct {
	actions.ActionRoute
	ButtonObj  blocks.ButtonConcrete
	HiddenBool bool
}

func (rac *BulkActionConcrete[T]) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.TableBulkAction, rac)
}
