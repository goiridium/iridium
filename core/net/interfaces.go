package net

import (
	"reflect"

	"github.com/goiridium/iridium/core/action/traits"
	"github.com/goiridium/iridium/core/blocks/config"
	"github.com/goiridium/iridium/network/wrapper"
)

type NetRegisterable interface {
	RegisterRoutes(mux wrapper.IMux)
	SetSlug(slug string)
	GetActionable() *traits.Actionable
}

// ModalFormDefinition creates the routable form owned by a modal action.
type ModalFormDefinition interface {
	NewModalFormRegisterable() NetRegisterable
}

// ModalConfigurable is implemented by NetRegisterable values (currently only
// *form.FormResolvable[T]) that know how to render themselves wrapped in a
// modal-style header: title + description.
// This may be expanded to model tables in the future for (advanced searching).
// This abstraction may be too much for a case of one, but thats alright for now.
type ModalConfigurable interface {
	WithModalChrome(title, description string)
}

// RecordLoader is a form that may load, and save into, the record its route
// names.
type RecordLoader interface {
	// LoadsRecordByDefault returns the form's model and the route parameter
	// that names its record. undecided reports whether it loads that record
	// only because no operation was set.
	LoadsRecordByDefault() (model reflect.Type, param string, undecided bool)
}

// ModalSizeConfigurable lets modal-capable registerables carry their
// presentation size in the response rather than on the request trigger.
type ModalSizeConfigurable interface {
	SetModalSize(size config.ModalSize)
}

// SubmitLabelConfigurable is implemented by NetRegisterable values that
// can customize their submit-button text.  Pulled out as its own
// interface because submit-label is a generic form concern - not modal-
// specific.  The action-modal flow uses it to route ModalSubmitLabel
// through to the underlying form without needing to know the form's
// generic parameter T.
type SubmitLabelConfigurable interface {
	SetSubmitLabel(label string)
}
