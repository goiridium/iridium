package action

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/action/actions"
)

type HeaderActionConcrete[T core.Model] struct {
	actions.ActionConcrete
	HiddenBool bool
}

func (rac *HeaderActionConcrete[T]) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.TableHeaderAction, rac)
}
