package rules

import (
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxPage"
)

// CustomArr allows you to use your own validation function for a multi-value field.
func CustomArr[M core.Model](fn CustomArrValidationCallback[M]) CustomRule[M] {
	return CustomRule[M]{
		DeterminesRequiredState: false,
		ValidationCallback:      fn,
	}
}

// Custom allows you to use your own validation function for a single-value field.
func Custom[M core.Model](fn CustomValidationCallback[M]) CustomRule[M] {
	return CustomRule[M]{
		DeterminesRequiredState: false,
		ValidationCallback: func(ctx *ctxPage.Field[M], value []string) (bool, string) {
			var v = ""
			if len(value) > 0 {
				v = value[0]
			}
			return fn(ctx, v)
		},
	}
}
