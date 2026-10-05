package rules

import (
	"fmt"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/context/ctxRules"
	"github.com/iridiumgo/iridium/i18n"
)

type otherTestModel struct{}

// validateRecovering runs a rule and reports a panic as an error.
func validateRecovering(rule IRule, ctx ctxRules.ICtxRule, value []string) (err error, panicked any) {
	defer func() { panicked = recover() }()
	return rule.Validate(ctx, value), nil
}

// A custom rule reads its field's form model, and asserted the context's type
// without checking it: one for another model (through Bail, which takes any
// rule) or a context that is not a form field's panicked at request time.
// Without internal asserts (production) it now fails the field with the
// general message and logs why.
func TestCustomRuleOnAnotherModelFailsTheFieldWithoutPanicking(t *testing.T) {
	previous := config.Config.EnableInternalAsserts
	config.Config.EnableInternalAsserts = false
	t.Cleanup(func() { config.Config.EnableInternalAsserts = previous })

	ran := false
	other := Custom[otherTestModel](func(*ctxForm.Field[otherTestModel]) error { ran = true; return nil })
	for name, tc := range map[string]struct {
		rule IRule
		ctx  ctxRules.ICtxRule
	}{
		"a rule for another model":             {other, NewFieldContext()},
		"inside Bail":                          {Bail(other), NewFieldContext()},
		"a context that is not a form field's": {other, nil},
		"no callback":                          {&CustomRule[TestStruct]{}, NewFieldContext()},
	} {
		err, panicked := validateRecovering(tc.rule, tc.ctx, []string{"x"})
		if panicked != nil {
			t.Errorf("%s: panicked: %v", name, panicked)
			continue
		}
		if err == nil || err.Error() != i18n.T("validation.general") {
			t.Errorf("%s: error %v, want the general validation message", name, err)
		}
	}
	if ran {
		t.Fatal("the other model's callback ran")
	}

	// With internal asserts on (development) the mistake stops the request
	// with a message naming the model.
	config.Config.EnableInternalAsserts = true
	_, panicked := validateRecovering(other, NewFieldContext(), []string{"x"})
	if message := fmt.Sprint(panicked); panicked == nil || !strings.Contains(message, "otherTestModel") || !strings.Contains(message, "TestStruct") {
		t.Fatalf("with asserts on: panic %q, want one naming both models", message)
	}
}
