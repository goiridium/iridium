package rules

import (
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/context/ctxRules"
)
import "github.com/iridiumgo/iridium/core"

// ValidationCallback represents the function signature for field validation
type ValidationCallback func(ctx ctxRules.ICtxRule, value []string) (bool, []string)
type CustomValidationCallback[M core.Model] func(ctx *ctxForm.Field[M], value string) (bool, []string)
type CustomArrValidationCallback[M core.Model] func(ctx *ctxForm.Field[M], value []string) (bool, []string)

type Rule struct {
	ValidationCallback ValidationCallback

	// CurrentlyRequired is a flag set by the validation rule itself. Certain rules and determine whether the field is required or not when run
	// This is used in the fields resolution layer to force set the field as required as determined by the current rule.
	CurrentlyRequired bool
}

func (r *Rule) Validate(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
	return r.ValidationCallback(ctx, value)
}

func (r *Rule) Required() bool {
	return r.CurrentlyRequired
}

type CustomRule[M core.Model] struct {
	ValidationCallback CustomArrValidationCallback[M]
	// CurrentlyRequired is a flag set by the validation rule itself. Certain rules and determine whether the field is required or not when run
	// This is used in the fields resolution layer to force set the field as required as determined by the current rule.
	CurrentlyRequired bool
}

func (cr *CustomRule[M]) Validate(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
	return cr.ValidationCallback(ctx.(*ctxForm.Field[M]), value)
}

func (cr *CustomRule[M]) Required() bool {
	return cr.CurrentlyRequired
}

type IRule interface {
	Validate(ctx ctxRules.ICtxRule, value []string) (bool, []string)
	Required() bool
}
