package net

import (
	"github.com/iridiumgo/iridium/core/action/traits"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type NetRegisterable interface {
	RegisterRoutes(mux wrapper.IMux)
	SetSlug(slug string)
	GetActionable() *traits.Actionable
}

// ModalConfigurable is implemented by NetRegisterable values (currently only
// *form.FormResolvable[T]) that know how to render themselves wrapped in a
// modal-style header — title + description + custom submit-button label +
// size class.
//
// Lives in the net package rather than form so the action package can drive
// it without importing form (which would create a cycle: action → form →
// action).  When ActionResolvable.ModalForm receives a registerable that
// implements this, it forwards the action's ModalTitle / ModalDescription /
// ModalSubmitLabel / ModalSize through.  Registerables that don't implement
// it simply render plain — silent no-op, no error.
//
// `size` is one of the form.ModalSize constants ("sm" / "md" / "lg" / "xl"
// / "full") or empty for the default.  Kept as a plain string at the
// interface boundary so callers don't have to import form just to construct
// the typed value.
type ModalConfigurable interface {
	WithModalChrome(title, description, submitLabel, size string)
}
