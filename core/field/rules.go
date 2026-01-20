package field

import (
	"github.com/iridiumgo/iridium/core/context/ctxRules"
	"github.com/iridiumgo/iridium/core/rules"
)

func RunFieldValidation(ctx ctxRules.ICtxRule, value []string, baseFieldRules []rules.IRule, implicit []rules.IRule) (bool, string) {
	if !ctx.WillValidate() {
		return false, ""
	}
	// Run registered rules (if any)
	r := append(baseFieldRules, implicit...)
	for _, rule := range r {
		ok, msg := rule.Validate(ctx, value)
		if !ok {
			return true, msg
		}
	}
	return false, ""
}
