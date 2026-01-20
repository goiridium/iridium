package field

import (
	"github.com/iridiumgo/iridium/core/context/ctxRules"
	"github.com/iridiumgo/iridium/core/rules"
)

func RunFieldValidation(ctx ctxRules.ICtxRule, value []string, baseFieldRules []rules.IRule, implicit []rules.IRule) (bool, []string) {
	var validationMsgs []string
	var failed bool
	if !ctx.WillValidate() {
		return false, validationMsgs
	}
	// Run registered rules (if any)
	r := append(baseFieldRules, implicit...)
	for _, rule := range r {
		ok, msg := rule.Validate(ctx, value)
		if !ok {
			failed = true
			validationMsgs = append(validationMsgs, msg...)
		}
	}
	return failed, validationMsgs
}
