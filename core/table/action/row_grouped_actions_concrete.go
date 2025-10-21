package action

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/blocks"
	"github.com/iridiumgo/iridium/core/layout/menu"
)

type RowGroupedActionsConcrete struct {
	Menu    menu.MenuConcrete
	Trigger blocks.ButtonConcrete
}

func (rac *RowGroupedActionsConcrete) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.TableGroupedActions, rac)
}
