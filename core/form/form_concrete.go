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
	// ModalChromeObj — when non-nil — wraps the rendered form in a modal-
	// style header (title + description) and overrides the submit button
	// label.  Set by FormResolvable.WithModalChrome via the action-modal
	// flow; nil for ordinary form pages.
	ModalChromeObj *ModalChrome
}

func (fi *FormConcrete) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.FormViewBase, fi)
}
