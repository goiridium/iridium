package ctxform

import "github.com/goiridium/iridium/core/context/ctxbase"

// SelectSearch is the context of a select's SearchResultsUsing callback.
type SelectSearch struct {
	ctxbase.Context
	// Search is what was typed in the select's search box, without the
	// spaces around it.
	Search string
}
