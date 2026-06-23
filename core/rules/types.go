package rules

import (
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/context/ctxRules"
)

type ValidationError struct {
	Messages []string
}

func (e *ValidationError) Error() string {
	if e.Messages != nil && len(e.Messages) > 0 {
		return e.Messages[0]
	}
	return "validation error"
}

func NewValidationError(message string) *ValidationError {
	return &ValidationError{
		Messages: []string{message},
	}
}

// ValidationCallback represents the function signature for field validation
type ValidationCallback func(ctx ctxRules.ICtxRule, value []string) *ValidationError
type CustomValidationCallback[M core.Model] func(ctx *ctxForm.Field[M]) *ValidationError

type Rule struct {
	ValidationCallback ValidationCallback

	// CurrentlyRequired is a flag set by the validation rule itself. Certain rules and determine whether the field is required or not when run
	// This is used in the fields resolution layer to force set the field as required as determined by the current rule.
	CurrentlyRequired bool

	// RequiredFn, when non-nil, computes requiredness dynamically from the live
	// validation context, overriding CurrentlyRequired. Dynamic constructors
	// (Conditional, Dynamic) set it so a skipped or aggregated rule reports the
	// correct required state. The field resolution feeds the result back into
	// the field's RequiredBool (the asterisk) after validation, so the UI
	// follows the dynamic state too.
	RequiredFn func(ctx ctxRules.ICtxRule) bool
}

func (r *Rule) Validate(ctx ctxRules.ICtxRule, value []string) *ValidationError {
	return r.ValidationCallback(ctx, value)
}

func (r *Rule) Required(ctx ctxRules.ICtxRule) bool {
	if r.RequiredFn != nil {
		return r.RequiredFn(ctx)
	}
	return r.CurrentlyRequired
}

type CustomRule[M core.Model] struct {
	ValidationCallback      CustomValidationCallback[M]
	ValueValidationCallback func(ctx *ctxForm.Field[M], value []string) *ValidationError
	// CurrentlyRequired is a flag set by the validation rule itself. Certain rules and determine whether the field is required or not when run
	// This is used in the fields resolution layer to force set the field as required as determined by the current rule.
	CurrentlyRequired bool
}

func (cr *CustomRule[M]) Validate(ctx ctxRules.ICtxRule, value []string) *ValidationError {
	fieldCtx := ctx.(*ctxForm.Field[M])
	if cr.ValueValidationCallback != nil {
		if err := cr.ValueValidationCallback(fieldCtx, value); err != nil {
			return err
		}
		return nil
	}
	if cr.ValidationCallback == nil {
		return NewValidationError("no validation callback provided for custom rule")
	}
	if err := cr.ValidationCallback(fieldCtx); err != nil {
		return err
	}
	return nil
}

func (cr *CustomRule[M]) Required(ctx ctxRules.ICtxRule) bool {
	return cr.CurrentlyRequired
}

type IRule interface {
	Validate(ctx ctxRules.ICtxRule, value []string) *ValidationError
	Required(ctx ctxRules.ICtxRule) bool
}
