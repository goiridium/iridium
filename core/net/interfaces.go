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
// modal-style header: title + description.
// This may be expanded to model tables in the future for (advanced searching).
// This abstraction may be too much for a case of one, but thats alright for now.
type ModalConfigurable interface {
	WithModalChrome(title, description string)
}
