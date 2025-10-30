package defaults

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/view/layout"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/form"
	viewForm "github.com/iridiumgo/iridium/view/layout/form"
)

func formViews() {
	bootstrap.RegisterNamedView(
		views.FormViewBase, func(v form.FormConcrete) (templ.Component, error) {
			concreteForm := viewForm.NewForm(v)
			return concreteForm.Component(), nil
		},
	)

	bootstrap.RegisterNamedView(
		views.FormViewExternal, func(v form.FormConcrete) (templ.Component, error) {
			concreteForm := viewForm.NewForm(v)
			comp := layout.ExternalRoot(concreteForm.Component())
			return comp, nil
		},
	)
}
