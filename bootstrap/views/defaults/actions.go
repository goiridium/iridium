package defaults

import (
	"github.com/a-h/templ"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/views"
	"github.com/asosick/iridium/core/action"
	actionView "github.com/asosick/iridium/view/components/action"
)

func actionViews() {
	bootstrap.RegisterNamedView[*action.ActionConcrete](
		views.ActionView, func(v *action.ActionConcrete) (templ.Component, error) {
			return actionView.NewAction(*v).Component(), nil
		},
	)
}
