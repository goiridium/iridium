package ctxForm

import "github.com/goiridium/iridium/core/context"

type SelectSearch struct {
	context.Context
	Search string
}
