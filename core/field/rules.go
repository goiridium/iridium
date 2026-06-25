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
	seenMessages := map[string]struct{}{}
	for _, rule := range r {
		err := rule.Validate(ctx, value)
		if err != nil {
			out.Failed = true
			appendValidationMessage(out, seenMessages, err.Error())
		}
		if out.NowRequired == false {
			out.NowRequired = rule.Required(ctx)
		}
	}

	// Merge any messages recorded imperatively via ctx.Fail(...) from a user
	// callback (a custom rule, or a mutate hook that ran earlier this request).
	// Fail is the imperative equivalent of a rule returning (false, msg): it
	// marks the field invalid and surfaces the message. We assert against an
	// inline interface so the rules package needn't depend on ctxForm.
	if failer, ok := ctx.(interface{ PendingFailures() []string }); ok {
		if msgs := failer.PendingFailures(); len(msgs) > 0 {
			out.Failed = true
			for _, msg := range msgs {
				appendValidationMessage(out, seenMessages, msg)
			}
		}
	}
	return out
}

func appendValidationMessage(out *ValidationResult, seen map[string]struct{}, msg string) {
	if _, ok := seen[msg]; ok {
		return
	}
	seen[msg] = struct{}{}
	out.ValidationMsgs = append(out.ValidationMsgs, msg)
}
