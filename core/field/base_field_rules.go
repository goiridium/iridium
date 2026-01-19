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

func (br *UserDefinedRules[T]) GetRuleList() []rules.IRule {
	var iRules []rules.IRule
	for _, r := range br.ValidationRulesArr {
		iRules = append(iRules, r)
	}
	for _, r := range br.CustomValidationRulesArr {
		iRules = append(iRules, r)
	}
	return iRules
}
