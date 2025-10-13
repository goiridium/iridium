package action

import (
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/action/actions"
)

type RowActionConcrete struct {
	actions.ActionConcrete
}

func (rac *RowActionConcrete) GetHTMXParams() map[string]any {

}

func (rac *RowActionConcrete) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.TableRowAction, rac)
}
