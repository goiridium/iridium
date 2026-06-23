package rules

import (
	"github.com/iridiumgo/iridium/core"
)

// Custom allows you to use your own validation function.
func Custom[M core.Model](fn CustomValidationCallback[M]) *CustomRule[M] {
	return &CustomRule[M]{
		CurrentlyRequired:  false,
		ValidationCallback: fn,
	}
}
