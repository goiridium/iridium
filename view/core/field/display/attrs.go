// Package display holds the views of display fields (core/field/display).
package display

import (
	stdcontext "context"

	"github.com/a-h/templ"

	"github.com/goiridium/iridium/core/security/csp"
	"github.com/goiridium/iridium/view/blocks"
	"github.com/goiridium/iridium/view/blocks/fields"
)

// labelled is a display field as its value element needs it.
type labelled interface {
	GetID() string
	GetLabel() string
}

// valueAttributes are the attributes of the element holding a field's
// value: its id, the label naming it, class and the app's own attributes.
func valueAttributes(ctx stdcontext.Context, f labelled, class string, own templ.Attributes) (string, templ.Attributes) {
	merged, attrs := blocks.MergeClass(class, own)
	out := make(templ.Attributes, len(attrs)+2)
	for key, value := range attrs {
		out[key] = value
	}
	out["id"] = f.GetID()
	if f.GetLabel() != "" {
		out["aria-labelledby"] = fields.LabelID(f.GetID())
	}
	return merged, csp.WithHTMXNonce(ctx, out)
}
