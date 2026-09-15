package field

import (
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/rules"
)

type UserDefinedRules[T core.Model] struct {
	ValidationRulesArr       []*rules.Rule
	CustomValidationRulesArr []*rules.CustomRule[T]
	ImplicitRulesBool        bool
}

func NewUserDefinedRules[T core.Model]() *UserDefinedRules[T] {
	return &UserDefinedRules[T]{
		ImplicitRulesBool:        true,
		ValidationRulesArr:       []*rules.Rule{},
		CustomValidationRulesArr: []*rules.CustomRule[T]{},
	}
}

func (bf *UserDefinedRules[T]) AddRule(rr ...*rules.Rule) {
	bf.ValidationRulesArr = append(bf.ValidationRulesArr, rr...)
}
func (bf *UserDefinedRules[T]) AddCustomRule(rr ...*rules.CustomRule[T]) {
	bf.CustomValidationRulesArr = append(bf.CustomValidationRulesArr, rr...)
}

// Copy returns a shallow-independent copy that shares the individual rule
// pointers but owns its own slices, so AddRule/AddCustomRule on the copy do
// not mutate the original definition.
func (bf *UserDefinedRules[T]) Copy() *UserDefinedRules[T] {
	if bf == nil {
		return nil
	}
	return &UserDefinedRules[T]{
		ValidationRulesArr:       append([]*rules.Rule(nil), bf.ValidationRulesArr...),
		CustomValidationRulesArr: append([]*rules.CustomRule[T](nil), bf.CustomValidationRulesArr...),
		ImplicitRulesBool:        bf.ImplicitRulesBool,
	}
}

func (br *UserDefinedRules[T]) GetRules() []rules.IRule {
	var iRules []rules.IRule
	for _, r := range br.ValidationRulesArr {
		iRules = append(iRules, r)
	}
	for _, r := range br.CustomValidationRulesArr {
		iRules = append(iRules, r)
	}
	return iRules
}
