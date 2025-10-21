package defaults

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/table/action"
	"github.com/iridiumgo/iridium/view/components/table/actions"
)

func tableViews() {
	bootstrap.RegisterNamedView[*action.RowGroupedActionsConcrete](
		views.TableGroupedActions, func(u *action.RowGroupedActionsConcrete) (templ.Component, error) {
			return actions.NewRowGroupedActions(*u).Component(), nil
		},
	)
}
