package defaults

import (
	"github.com/a-h/templ"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/views"
	"github.com/asosick/iridium/core/form"
	viewForm "github.com/asosick/iridium/view/layout/form"
)

func forms() {
	bootstrap.RegisterNamedView(
		views.FormViewBase, func(v form.FormInstance) (templ.Component, error) {
			concreteForm := viewForm.NewConcreteForm(v)
			return concreteForm.Component(), nil
		},
	)
}
