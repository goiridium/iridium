package field

import (
	"github.com/iridiumgo/iridium/core/context/ctxRules"
	"github.com/iridiumgo/iridium/core/rules"
)

type ValidationResult struct {
	Failed         bool
	ValidationMsgs []string
	NowRequired    bool
}

func RunFieldValidation(ctx ctxRules.ICtxRule, value []string, baseFieldRules []rules.IRule, implicit []rules.IRule) *ValidationResult {
	if !ctx.WillValidate() {
		return &ValidationResult{}
	}
	// Run registered rules (if any)
	r := append(baseFieldRules, implicit...)
	out := &ValidationResult{Failed: false, ValidationMsgs: []string{}}
	for _, rule := range r {
		ok, msg := rule.Validate(ctx, value)
		if !ok {
			out.Failed = true
			out.ValidationMsgs = append(out.ValidationMsgs, msg...)
		}
		if out.NowRequired == false {
			out.NowRequired = rule.Required(ctx)
		}
	}
	return out
}
