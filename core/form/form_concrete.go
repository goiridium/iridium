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
	*id.FEIDable
	FieldsArr         []field.IField
	FooterActions     []actions.IActionConcrete
	GridColumnsMap    map[string]int
	ActionRouteStr    string
	LiveRouteStr      string
	DataRouteStr      string
	SubmitVisibleBool bool
	DisabledBool      bool
	CardBool          bool
	TouchedFields     []string
	HideFooterBool    bool
	SubmitLabelStr    string
	SubmitTooltipStr  string
	// SubmitButtonComponent, when non-nil, replaces the default submit button
	// (label + loader indicator). The caller owns the markup and is responsible
	// for rendering a type="submit" control. Tooltip wrapping is not applied.
	SubmitButtonComponent    templ.Component
	RequiresConfirmationBool bool
	ConfirmationTitleStr     string
	ConfirmationMessageStr   string
	WarnOnUnsavedChangesBool bool
	WarnOnRecordChangeBool   bool
	RecordIDStr              string
	RecordObservedAtInt      int64
	RecordInstanceIDStr      string
	StateTokenStr            string
	StateRevision            uint64
	StateDraftIDStr          string
	StateDirtyBool           bool
	// ModalHeaderObj when non-nil signals that this form is being
	// rendered inside a modal dialog. The form view itself ignores it
	// but it s a signal to swap out the view used to render itself.
	ModalHeaderObj *ModalHeader
}

func (fi *FormConcrete) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.FormViewBase, fi)
}
