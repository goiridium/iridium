package action

import (
	"github.com/iridiumgo/iridium/core/action/actions"
)

type RowActionConcrete struct {
	actions.ActionConcrete

	// postPath is the HTMX path to post to. It includes the ID of the row appened to the
	// route path contained inside the action concrete's ActionRouting struct.
	postPath string
}
