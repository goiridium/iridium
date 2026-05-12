package defaults

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/form"
	viewForm "github.com/iridiumgo/iridium/view/core/form"
	viewModal "github.com/iridiumgo/iridium/view/core/modal"
)

func formViews() {
	bootstrap.RegisterNamedView(
		views.FormViewBase, func(v *form.FormConcrete) (templ.Component, error) {
			concreteForm := viewForm.NewForm(v)
			return concreteForm.Component(), nil
		},
	)
	// Modal-wrapped form (action-modal flow's FILL view).  Re-uses the
	// same FormConcrete that FormViewBase takes - the wrapper templ adds
	// the header above and otherwise delegates to the form view.
	bootstrap.RegisterNamedView(
		views.FormViewModal, func(v *form.FormConcrete) (templ.Component, error) {
			return viewModal.NewModalForm(v).Component(), nil
		},
	)
}
