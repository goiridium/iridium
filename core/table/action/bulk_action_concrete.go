package action

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/action/actions"
)

type BulkActionConcrete[T any] struct {
	actions.ActionConcrete
	HiddenBool bool
}

func (rac *BulkActionConcrete[T]) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.TableBulkAction, rac)
}
