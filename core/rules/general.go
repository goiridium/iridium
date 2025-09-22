package rules

import (
	"strings"

	"github.com/asosick/iridium/core/context"
)

// ValidationCallback represents the function signature for field validation
type ValidationCallback[Context context.CustomContext] func(ctx Context, value []string) (bool, string)

// Required checks if a field has at least one non-empty value
func Required[Context context.CustomContext]() ValidationCallback[Context] {
	return func(ctx Context, value []string) (bool, string) {
		if len(value) == 0 {
			return false, "This field is required"
		}
		for _, v := range value {
			if strings.TrimSpace(v) != "" {
				return true, ""
			}
		}
		return false, "This field is required"
	}
}

// Custom allows you to use your own validation function. The value and context are passed as arguments.
func Custom[Context context.CustomContext](validationFunc func(value []string, ctx Context) (bool, string)) ValidationCallback[Context] {
	return func(ctx Context, value []string) (bool, string) {
		return validationFunc(value, ctx)
	}
}
