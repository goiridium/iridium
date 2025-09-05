package defaults

import (
	"github.com/a-h/templ"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/views"
	"github.com/asosick/iridium/core/action"
	actionView "github.com/asosick/iridium/view/components/action"
)

func RegisterActionViews() {
	bootstrap.RegisterNamedView[*action.ConcreteAction](
		views.ActionView, func(v *action.ConcreteAction) (templ.Component, error) {
			return actionView.NewAction(*v).Component(), nil
		},
	)
}
