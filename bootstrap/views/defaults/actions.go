package defaults

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/view/blocks"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/action/actions"
)

func actionViews() {
	bootstrap.RegisterNamedView[*actions.ActionConcrete](
		views.ActionView, func(v *actions.ActionConcrete) (templ.Component, error) {
			return blocks.NewButton(&v.ButtonObj).Component(), nil
		},
	)
}
