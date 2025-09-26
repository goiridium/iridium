package defaults

import (
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/action"
	actionView "github.com/iridiumgo/iridium/view/components/action"
)

func actionViews() {
	bootstrap.RegisterNamedView[*action.ActionConcrete](
		views.ActionView, func(v *action.ActionConcrete) (templ.Component, error) {
			return actionView.NewAction(*v).Component(), nil
		},
	)
}
