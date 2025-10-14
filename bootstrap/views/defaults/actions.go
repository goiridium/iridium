package defaults

import (
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/action/actions"
	actionView "github.com/iridiumgo/iridium/view/components/action"
)

func actionViews() {
	bootstrap.RegisterNamedView[*actions.ActionConcrete](
		views.ActionView, func(v *actions.ActionConcrete) (templ.Component, error) {
			return actionView.NewAction("a").Component(), nil
		},
	)
}
