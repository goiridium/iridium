package rules

import (
	"github.com/asosick/iridium/core/context"
)

// Custom allows you to use your own validation function. The value and context are passed as arguments.
func Custom[M any](validationFunc func(value []string, ctx *context.FieldContext[M]) (bool, string)) ValidationCallback[M] {
	return func(ctx *context.FieldContext[M], value []string) (bool, string) {
		return validationFunc(value, ctx)
	}
}
