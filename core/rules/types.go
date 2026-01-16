package rules

import (
	"github.com/iridiumgo/iridium/core/context/ctxPage"
)
import "github.com/iridiumgo/iridium/core"

// ValidationCallback represents the function signature for field validation
type ValidationCallback[M core.Model] func(ctx *ctxPage.Field[M], value []string) (bool, string)

type Rule[M core.Model] struct {
	ValidationCallback[M]
	DeterminesRequiredState bool
}
