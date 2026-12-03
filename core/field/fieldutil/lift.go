package fieldutil

import (
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxform"
)

// LiftFirstString is used as a wrapped to make dealing with form elements that are single valued easier.
// Form values are all stored as []string, but for some like a switch, it's annoying to force the user
// to do the conversion in their hooks. This is a QOL wrapper.
func LiftFirstString[T core.Model](
	fn func(state string, ctx *ctxform.Field[T]) (string, error),
) func(state []string, ctx *ctxform.Field[T]) ([]string, error) {
	return func(state []string, ctx *ctxform.Field[T]) ([]string, error) {
		in := ""
		if len(state) > 0 {
			in = state[0]
		}

		out, err := fn(in, ctx)
		return []string{out}, err
	}
}
