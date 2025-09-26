package rules

import "github.com/iridiumgo/iridium/core/context"

// ValidationCallback represents the function signature for field validation
type ValidationCallback[M any] func(ctx *context.FieldContext[M], value []string) (bool, string)
