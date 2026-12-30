package defaults

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium/bootstrap/views"
	"github.com/goiridium/iridium/core/form"
	viewForm "github.com/goiridium/iridium/view/core/form"
	viewModal "github.com/goiridium/iridium/view/core/modal"
)

func formViews() {
	register(
		views.FormViewBase, func(v *form.FormConcrete) (templ.Component, error) {
			concreteForm := viewForm.NewForm(v)
			return concreteForm.Component(), nil
		},
	)
	// Modal-wrapped form (action-modal flow's FILL view).  Re-uses the
	// same FormConcrete that FormViewBase takes - the wrapper templ adds
	// the header above and otherwise delegates to the form view.
	register(
		views.FormViewModal, func(v *form.FormConcrete) (templ.Component, error) {
			return viewModal.NewModalForm(v).Component(), nil
		},
	)
}
