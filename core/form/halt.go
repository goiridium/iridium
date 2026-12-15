package form

import (
	"errors"

	"github.com/goiridium/iridium/core/field"
)

// A halted action keeps its draft for the failure response. Other errors
// retain the normal lifecycle contract and return no resolved form.
func actionFailure(results *field.FormResolutionResult, err error) (*field.FormResolutionResult, error) {
	var halt *HaltError
	if errors.As(err, &halt) {
		return results, err
	}
	return nil, err
}

// HaltError is the error raised by a ctx.Halt(msg) call. The form lifecycle
// short-circuits on it, and the form resolvers recognise it (via errors.As) so
// they can re-render the current form instead of surfacing a hard 500.
//
// Msg is the user-facing reason. It is delivered to the user as a danger
// notification at the moment Halt is called (see FormLifecycleManager.halt), so
// the feedback fires regardless of how the current lifecycle stage unwinds.
type HaltError struct {
	Msg string
}

func (e *HaltError) Error() string { return e.Msg }

// Halts marks a halt as the form's own answer (callbackerr.Halter): a builder
// callback that returns ctx.Halt's error halts the form, as calling Halt
// does, rather than failing the request.
func (e *HaltError) Halts() bool { return true }

// FieldValidationError means a field failed normal validation while the form
// lifecycle was resolving a targeted field. It is not a hard server failure;
// live requests use it to re-render the form with the field messages visible.
type FieldValidationError struct {
	Field    string
	Messages []string
}

func (e *FieldValidationError) Error() string {
	return "The targeted field " + e.Field + " failed its validation checks"
}
