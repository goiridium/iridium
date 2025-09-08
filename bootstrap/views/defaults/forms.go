package defaults

import (
	"github.com/a-h/templ"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/views"
	"github.com/asosick/iridium/core/form"
	viewForm "github.com/asosick/iridium/view/layout/form"
)

func formViews() {
	bootstrap.RegisterNamedView(
		views.FormViewBase, func(v form.FormConcrete) (templ.Component, error) {
			concreteForm := viewForm.NewForm(v)
			return concreteForm.Component(), nil
		},
	)
}
