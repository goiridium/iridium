package rules

import "github.com/iridiumgo/iridium/core/context"
import "github.com/iridiumgo/iridium/core"

// ValidationCallback represents the function signature for field validation
type ValidationCallback[M core.Model] func(ctx *context.FieldContext[M], value []string) (bool, string)
