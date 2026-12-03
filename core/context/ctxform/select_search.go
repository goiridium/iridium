package ctxform

import "github.com/goiridium/iridium/core/context/ctxbase"

type SelectSearch struct {
	ctxbase.Context
	Search string
}
