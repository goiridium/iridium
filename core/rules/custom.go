package rules

import (
	"github.com/iridiumgo/iridium/core"
)

// Custom allows you to use your own validation function. The text of the
// error it returns is shown to the user under the field, as it is, so log an
// internal failure (a database error, say) and return NewValidationError with
// a message written for the user. See docs/forms.md, "A rule's error text is
// shown to the user".
func Custom[M core.Model](fn CustomValidationCallback[M]) *CustomRule[M] {
	return &CustomRule[M]{
		CurrentlyRequired:  false,
		ValidationCallback: fn,
	}
}
