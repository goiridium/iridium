package rules

import (
	"reflect"

	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxrules"
	"github.com/goiridium/iridium/core/logger"
)

// ValidationError is a rule's refusal. Its message is written for the user,
// so the upload route shows it where it would hide any other error.
type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string { return e.Message }

// NewValidationError returns a refusal whose message the user sees.
func NewValidationError(message string) error {
	return &ValidationError{Message: message}
}

// ValidationCallback represents the function signature for field validation
type ValidationCallback func(ctx ctxrules.ICtxRule, value []string) error
type CustomValidationCallback[M core.Model] func(ctx *ctxform.Field[M]) error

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
	RequiredFn func(ctx ctxrules.ICtxRule) bool

	// required marks the rule Required made, so a field's Required(false) can
	// drop it again (see WithoutRequired).
	required bool
}

// WithoutRequired returns rs without the rules Required made.
func WithoutRequired(rs []*Rule) []*Rule {
	kept := rs[:0:0]
	for _, r := range rs {
		if r == nil || !r.required {
			kept = append(kept, r)
		}
	}
	return kept
}

func (r *Rule) Validate(ctx ctxrules.ICtxRule, value []string) error {
	return r.ValidationCallback(ctx, value)
}

func (r *Rule) Required(ctx ctxrules.ICtxRule) bool {
	if r.RequiredFn != nil {
		return r.RequiredFn(ctx)
	}
	return r.CurrentlyRequired
}

type CustomRule[M core.Model] struct {
	ValidationCallback      CustomValidationCallback[M]
	ValueValidationCallback func(ctx *ctxform.Field[M], value []string) error
	// CurrentlyRequired is a flag set by the validation rule itself. Certain rules and determine whether the field is required or not when run
	// This is used in the fields resolution layer to force set the field as required as determined by the current rule.
	CurrentlyRequired bool
}

func (cr *CustomRule[M]) Validate(ctx ctxrules.ICtxRule, value []string) error {
	// A custom rule reads its form's model, so it runs only on a field of a
	// form over M. Anything else is a mistake in the form's definition: it
	// stops the request where internal asserts are on, and otherwise fails
	// the field without telling the user more.
	fieldCtx, ok := ctxform.FieldFrom[M](ctx)
	if !ok {
		// Name the field context inside a rule's, which says which model.
		got := any(ctx)
		if rule, isRule := ctx.(*ctxform.RuleContext); isRule && rule != nil {
			got = rule.Field()
		}
		logger.Assert("custom rule for %s ran with a %T context; attach it to a field of a form over %[1]s", reflect.TypeFor[M](), got)
		return NewValidationError(Message(ctx, "validation.general"))
	}
	if cr.ValueValidationCallback != nil {
		if err := cr.ValueValidationCallback(fieldCtx, value); err != nil {
			return err
		}
		return nil
	}
	if cr.ValidationCallback == nil {
		logger.Assert("custom rule for %s has no validation callback", reflect.TypeFor[M]())
		return NewValidationError(Message(ctx, "validation.general"))
	}
	if err := cr.ValidationCallback(fieldCtx); err != nil {
		return err
	}
	return nil
}

func (cr *CustomRule[M]) Required(ctx ctxrules.ICtxRule) bool {
	return cr.CurrentlyRequired
}

type IRule interface {
	Validate(ctx ctxrules.ICtxRule, value []string) error
	Required(ctx ctxrules.ICtxRule) bool
}
