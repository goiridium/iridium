package field

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/context/ctxPage"
	"github.com/iridiumgo/iridium/core/field/fieldUtil"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/rules"
	"github.com/iridiumgo/iridium/core/util"
)

type BaseFieldResolvable[T core.Model] struct {
	IDStr                       string
	Name                        string
	FormPathNameStr             string
	RequiredBool                util.Resolvable[*ctxPage.Field[T], bool]
	LabelStr                    util.Resolvable[*ctxPage.Field[T], string]
	InlineBool                  util.Resolvable[*ctxPage.Field[T], bool]
	ColumnSpanMap               util.Resolvable[*ctxPage.Field[T], map[string]int]
	DefaultValueArr             util.Resolvable[*ctxPage.Field[T], []string]
	DisabledBool                util.Resolvable[*ctxPage.Field[T], bool]
	ReadOnlyBool                util.Resolvable[*ctxPage.Field[T], bool]
	ValidationRulesFn           []rules.Rule
	CustomValidationRulesFn     []rules.CustomRule[T]
	ImplicitRulesBool           bool
	AttributesMap               util.Resolvable[*ctxPage.Field[T], templ.Attributes]
	MutateStateBeforeValidateFn func(state []string, ctx *ctxPage.Field[T]) ([]string, error)
	MutateStateBeforeFillFn     func(state []string, ctx *ctxPage.Field[T]) ([]string, error)
	AfterStateUpdatedFn         func(state []string, ctx *ctxPage.Field[T]) ([]string, error)
}

func NewBaseFieldResolvable[T core.Model](name string) *BaseFieldResolvable[T] {
	return &BaseFieldResolvable[T]{
		IDStr:                       fieldUtil.SanitizeNameToId(name),
		Name:                        name,
		FormPathNameStr:             name,
		LabelStr:                    util.Resolvable[*ctxPage.Field[T], string]{StaticValue: name, IsStatic: true},
		ColumnSpanMap:               util.Resolvable[*ctxPage.Field[T], map[string]int]{StaticValue: map[string]int{}, IsStatic: true},
		DefaultValueArr:             util.Resolvable[*ctxPage.Field[T], []string]{StaticValue: []string{}, IsStatic: true},
		ValidationRulesFn:           []rules.Rule{},
		CustomValidationRulesFn:     []rules.CustomRule[T]{},
		ImplicitRulesBool:           true,
		AttributesMap:               util.Resolvable[*ctxPage.Field[T], templ.Attributes]{StaticValue: templ.Attributes{}, IsStatic: true},
		MutateStateBeforeValidateFn: func(state []string, ctx *ctxPage.Field[T]) ([]string, error) { return state, nil },
		MutateStateBeforeFillFn:     func(state []string, ctx *ctxPage.Field[T]) ([]string, error) { return state, nil },
		AfterStateUpdatedFn:         func(state []string, ctx *ctxPage.Field[T]) ([]string, error) { return state, nil },
	}
}

func (bf *BaseFieldResolvable[T]) GetId() string {
	return bf.IDStr
}

func (bf *BaseFieldResolvable[T]) GetName() string {
	return bf.Name
}

func (bf *BaseFieldResolvable[T]) GetFullPathName() string {
	return bf.FormPathNameStr
}

func (bf *BaseFieldResolvable[T]) IGetDefaultValue() []string {
	return []string{}
}

func (bf *BaseFieldResolvable[T]) AddRule(rules ...rules.Rule) {
	bf.ValidationRulesFn = append(bf.ValidationRulesFn, rules...)
}

func (bf *BaseFieldResolvable[T]) Copy() *BaseFieldResolvable[T] {
	return &BaseFieldResolvable[T]{
		IDStr:                       bf.IDStr,
		Name:                        bf.Name,
		FormPathNameStr:             bf.FormPathNameStr,
		RequiredBool:                bf.RequiredBool,
		LabelStr:                    bf.LabelStr,
		ColumnSpanMap:               bf.ColumnSpanMap,
		DefaultValueArr:             bf.DefaultValueArr,
		DisabledBool:                bf.DisabledBool,
		ReadOnlyBool:                bf.ReadOnlyBool,
		ValidationRulesFn:           bf.ValidationRulesFn,
		CustomValidationRulesFn:     bf.CustomValidationRulesFn,
		ImplicitRulesBool:           bf.ImplicitRulesBool,
		AttributesMap:               bf.AttributesMap,
		MutateStateBeforeValidateFn: bf.MutateStateBeforeFillFn,
		MutateStateBeforeFillFn:     bf.MutateStateBeforeFillFn,
		AfterStateUpdatedFn:         bf.AfterStateUpdatedFn,
		InlineBool:                  bf.InlineBool,
	}
}

func (r *BaseFieldResolvable[T]) ISetNestedPrefixKey(prefix string) {
	r.FormPathNameStr = prefix + "+" + r.FormPathNameStr
}

func (r *BaseFieldResolvable[T]) ISetRelationshipPrefixKey(prefix string) {
	r.FormPathNameStr = prefix + "." + r.FormPathNameStr
}

func (r *BaseFieldResolvable[T]) IDisable() {
	util.SetFieldValue(&r.DisabledBool, true)
}

// GetAfterStateUpdated returns your AfterStateUpdated callback method.
func (r *BaseFieldResolvable[T]) GetAfterStateUpdated() func(state []string, ctx *ctxPage.Field[T]) ([]string, error) {
	return r.AfterStateUpdatedFn
}

// GetMutateStateBeforeValidate returns your MutateStateBeforeValidate callback method.
func (ir *BaseFieldResolvable[T]) GetMutateStateBeforeValidate() func(state []string, ctx *ctxPage.Field[T]) ([]string, error) {
	return ir.MutateStateBeforeValidateFn
}

// GetMutateStateBeforeFill returns your MutateStateBeforeFill callback method.
func (ir *BaseFieldResolvable[T]) GetMutateStateBeforeFill() func(state []string, ctx *ctxPage.Field[T]) ([]string, error) {
	return ir.MutateStateBeforeFillFn
}

func (rg *BaseFieldResolvable[T]) GetFormPathNameStr() string {
	return rg.FormPathNameStr
}
