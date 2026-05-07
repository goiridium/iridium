package form

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/iridium/id"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/field"
)

type FormConcrete struct {
	*id.FEIdable
	FieldsArr         []field.IField
	FooterActions     []actions.IActionConcrete
	GridColumnsMap    map[string]int
	ActionRouteStr    string
	LiveRouteStr      string
	DataRouteStr      string
	SubmitVisibleBool bool
	DisabledBool      bool
	TouchedFields     []string
	HideFooterBool    bool
	SubmitLabelStr    string
	// ModalHeaderObj — when non-nil — signals that this form is being
	// rendered inside a modal dialog. The form view itself ignores it;
	// the modal-form WRAPPER view (view/core/modal/modal_form.templ)
	// reads it to render the title + description header above the form.
	// Kept on FormConcrete because both views resolve from the same
	// concrete instance.
	ModalHeaderObj *ModalHeader
}

func (fi *FormConcrete) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.FormViewBase, fi)
}
