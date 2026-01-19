package field

import (
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/rules"
)

type BaseFieldRules[T core.Model] struct {
	ValidationRulesFn       []rules.Rule
	CustomValidationRulesFn []rules.CustomRule[T]
	ImplicitRulesArr        *collections.OrderedMap[string, rules.Rule]
	ImplicitRulesBool       bool
}

func NewBaseFieldRules[T core.Model]() *BaseFieldRules[T] {
	return &BaseFieldRules[T]{
		ImplicitRulesBool:       true,
		ValidationRulesFn:       []rules.Rule{},
		CustomValidationRulesFn: []rules.CustomRule[T]{},
		ImplicitRulesArr:        collections.NewOrderedMap[string, rules.Rule](),
	}
}

func (bf *BaseFieldRules[T]) AddRule(rr ...rules.Rule) {
	bf.ValidationRulesFn = append(bf.ValidationRulesFn, rr...)
}
func (bf *BaseFieldRules[T]) AddCustomRule(rr ...rules.CustomRule[T]) {
	bf.CustomValidationRulesFn = append(bf.CustomValidationRulesFn, rr...)
}
func (br *BaseFieldRules[T]) AddImplicitRule(name string, rr rules.Rule) {
	br.ImplicitRulesArr.Set(name, rr)
}
func (br *BaseFieldRules[T]) AddImplicitRules(rrs map[string]rules.Rule) {
	for k, v := range rrs {
		br.ImplicitRulesArr.Set(k, v)
	}
}

func (br *BaseFieldRules[T]) RemoveImplicitRule(name ...string) {
	for _, n := range name {
		br.ImplicitRulesArr.Delete(n)
	}
}
func (br *BaseFieldRules[T]) ClearImplicitRules() {
	br.ImplicitRulesArr = collections.NewOrderedMap[string, rules.Rule]()
}

func (br *BaseFieldRules[T]) GetRuleList() []rules.IRule {
	var iRules []rules.IRule
	for _, r := range br.ValidationRulesFn {
		iRules = append(iRules, &r)
	}
	for _, r := range br.CustomValidationRulesFn {
		iRules = append(iRules, &r)
	}
	return iRules
}
