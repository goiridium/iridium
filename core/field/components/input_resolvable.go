package components

import (
	"github.com/asosick/iridium-icons/icon"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/field"
	"github.com/asosick/iridium/core/logger"
	"github.com/asosick/iridium/core/rules"
	"github.com/asosick/iridium/core/util"
)

type InputResolvable[M any, Context context.FieldContext[M]] struct {
	field.BaseFormFieldResolvable[M, context.FieldContext[M]]
	TextStr        util.Resolvable[context.FieldContext[M], string]
	ActionFn       util.Resolvable[context.FieldContext[M], func()]
	DescriptionStr util.Resolvable[context.FieldContext[M], string]
	InlineBool     util.Resolvable[context.FieldContext[M], bool]
	SuffixIconObj  util.Resolvable[context.FieldContext[M], *icon.Icon]
	PrefixIconObj  util.Resolvable[context.FieldContext[M], *icon.Icon]
	resolver       bootstrap.ResolvableFunc
}

func NewInputResolvable[M any](name string) *InputResolvable[M, context.FieldContext[M]] {
	return &InputResolvable[M, context.FieldContext[M]]{
		BaseFormFieldResolvable: *field.NewBaseFormFieldResolvable[M, context.FieldContext[M]](name),
		ActionFn: util.Resolvable[context.FieldContext[M], func()]{StaticValue: func() {
			logger.Assert("ActionFN not implemented for InputConcrete. This is a bug. Please report it.")
		}, IsStatic: true},
	}
}

func (i *InputResolvable[M, Context]) Resolve(context *context.FieldContext[M]) field.IFormField {
	return &InputConcrete{
		BaseFormFieldConcrete: i.BaseFormFieldResolvable.Resolve(context),
		TextStr:               i.TextStr.Get(context),
		ActionFn:              i.ActionFn.Get(context),
		DescriptionStr:        i.DescriptionStr.Get(context),
		InlineBool:            i.InlineBool.Get(context),
		SuffixIconObj:         i.SuffixIconObj.Get(context),
		PrefixIconObj:         i.PrefixIconObj.Get(context),
	}
}

// Form hooks
func (i *InputResolvable[M, Context]) AfterStateHydrated(fn func(state []string, ctx *context.FieldContext[M]) ([]string, error)) *InputResolvable[M, Context] {
	i.AfterStateHydratedFn = fn
	return i

}

func (i *InputResolvable[M, Context]) GetAfterStateHydrated() func(state []string, ctx *context.FieldContext[M]) ([]string, error) {
	return i.AfterStateHydratedFn
}

func (i *InputResolvable[M, Context]) AfterStateUpdated(fn func(state []string, ctx *context.FieldContext[M]) ([]string, error)) *InputResolvable[M, Context] {
	i.AfterStateUpdatedFn = fn
	return i
}

func (i *InputResolvable[M, Context]) GetAfterStateUpdated() func(state []string, ctx *context.FieldContext[M]) ([]string, error) {
	return i.AfterStateUpdatedFn
}

// Setters
func (i *InputResolvable[M, Context]) Label(label string) *InputResolvable[M, Context] {
	util.SetFieldValue(&i.LabelStr, label)
	return i
}

func (i *InputResolvable[M, Context]) LabelFn(label func(ctx *context.FieldContext[M]) string) *InputResolvable[M, Context] {
	util.SetFieldValue(&i.LabelStr, label)
	return i
}

func (i *InputResolvable[M, Context]) DefaultValue(value string) *InputResolvable[M, Context] {
	util.SetFieldValue(&i.DefaultValueArr, []string{value})
	return i
}

func (i *InputResolvable[M, Context]) DefaultValueFn(value func(ctx *context.FieldContext[M]) string) *InputResolvable[M, Context] {
	util.SetFieldValue(&i.DefaultValueArr, value)
	return i
}

func (i *InputResolvable[M, Context]) Disabled() *InputResolvable[M, Context] {
	util.SetFieldValue(&i.DisabledBool, true)
	return i
}

func (i *InputResolvable[M, Context]) DisabledFn(value func(ctx *context.FieldContext[M]) bool) *InputResolvable[M, Context] {
	util.SetFieldValue(&i.DisabledBool, value)
	return i
}

func (i *InputResolvable[M, Context]) SuffixIcon(icon any) *InputResolvable[M, Context] {
	util.SetFieldValue(&i.SuffixIconObj, icon)
	return i
}

func (i *InputResolvable[M, Context]) SuffixIconFn(icon func(ctx *context.FieldContext[M]) string) *InputResolvable[M, Context] {
	util.SetFieldValue(&i.SuffixIconObj, icon)
	return i
}

func (i *InputResolvable[M, Context]) PrefixIcon(icon any) *InputResolvable[M, Context] {
	util.SetFieldValue(&i.PrefixIconObj, icon)
	return i
}

func (i *InputResolvable[M, Context]) PrefixIconFn(icon func(ctx *context.FieldContext[M]) string) *InputResolvable[M, Context] {
	util.SetFieldValue(&i.PrefixIconObj, icon)
	return i
}

func (i *InputResolvable[M, Context]) Attributes(attributes any) *InputResolvable[M, Context] {
	util.SetFieldValue(&i.AttributesMap, attributes)
	return i
}

func (i *InputResolvable[M, Context]) AttributesFn(attributes func(ctx *context.FieldContext[M]) map[string]any) *InputResolvable[M, Context] {
	util.SetFieldValue(&i.AttributesMap, attributes)
	return i
}

func (i *InputResolvable[M, Context]) Inline() *InputResolvable[M, Context] {
	util.SetFieldValue(&i.InlineBool, true)
	return i
}

func (i *InputResolvable[M, Context]) InlineFn(value func(ctx *context.FieldContext[M]) bool) *InputResolvable[M, Context] {
	util.SetFieldValue(&i.InlineBool, value)
	return i
}

func (i *InputResolvable[M, Context]) Rules(fns ...rules.ValidationCallback[M]) *InputResolvable[M, Context] {
	i.ValidationRulesFn = fns
	return i
}

func (i *InputResolvable[M, Context]) Live() *InputResolvable[M, Context] {
	util.SetFieldValue(&i.BaseFormFieldResolvable.LiveBool, true)
	return i
}

func (i *InputResolvable[M, Context]) LiveFn(value func(ctx *context.FieldContext[M]) bool) *InputResolvable[M, Context] {
	util.SetFieldValue(&i.BaseFormFieldResolvable.LiveBool, value)
	return i
}

func (i *InputResolvable[M, Context]) Debounce(debounce any) *InputResolvable[M, Context] {
	util.SetFieldValue(&i.BaseFormFieldResolvable.DebounceStr, debounce)
	return i
}

func (i *InputResolvable[M, Context]) DebounceFn(debounce func(ctx *context.FieldContext[M]) string) *InputResolvable[M, Context] {
	util.SetFieldValue(&i.BaseFormFieldResolvable.DebounceStr, debounce)
	return i
}

func (i *InputResolvable[M, Context]) Required() *InputResolvable[M, Context] {
	i.RequiredBool = util.Resolvable[context.FieldContext[M], bool]{StaticValue: true, IsStatic: true}
	i.ValidationRulesFn = append(i.ValidationRulesFn, rules.Required[M]())
	return i
}

// Interface Setters

func (i *InputResolvable[M, Context]) ISetDefaultValue(value []string) {
	i.DefaultValueArr = util.Resolvable[context.FieldContext[M], []string]{StaticValue: value, IsStatic: true}
}

func (i *InputResolvable[M, Context]) ISetDisabled(value bool) {
	i.DisabledBool = util.Resolvable[context.FieldContext[M], bool]{StaticValue: value, IsStatic: true}
}

func (i *InputResolvable[M, Context]) ISetPrefixKey(value string) {
	i.Name = value + "+" + i.Name
}

// Getters

// Copy

func (i *InputResolvable[M, Context]) Copy() field.IFormFieldResolvable[context.FieldContext[M]] {
	return &InputResolvable[M, context.FieldContext[M]]{
		BaseFormFieldResolvable: i.BaseFormFieldResolvable.Copy(),
		TextStr:                 i.TextStr,
		ActionFn:                i.ActionFn,
		DescriptionStr:          i.DescriptionStr,
		InlineBool:              i.InlineBool,
		SuffixIconObj:           i.SuffixIconObj,
		PrefixIconObj:           i.PrefixIconObj,
	}
}
