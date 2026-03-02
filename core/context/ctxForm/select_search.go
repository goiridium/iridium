package ctxForm

import "github.com/iridiumgo/iridium/core/context"

type SelectSearch struct {
	context.Context
	Search string
}
