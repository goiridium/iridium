package rules

import (
	"github.com/iridiumgo/iridium/core/context/page"
)
import "github.com/iridiumgo/iridium/core"

// ValidationCallback represents the function signature for field validation
type ValidationCallback[M core.Model] func(ctx *ctxPage.FieldContext[M], value []string) (bool, string)
