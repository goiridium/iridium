package ctxForm

import "github.com/goiridium/iridium/core/context/ctxBase"

type SelectSearch struct {
	ctxBase.Context
	Search string
}
