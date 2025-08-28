package components

import (
	"github.com/asosick/iridium-icons/icon"

	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/field"
	"github.com/asosick/iridium/core/logger"
	"github.com/asosick/iridium/core/rules"
	"github.com/asosick/iridium/core/util"
)

type ResolvableInput[M any, Context context.FieldContext[M]] struct {
	field.BaseResolvableFormField[M, context.FieldContext[M]]
	TextStr        util.Resolvable[context.FieldContext[M], string]
	ActionFn       util.Resolvable[context.FieldContext[M], func()]
	DescriptionStr util.Resolvable[context.FieldContext[M], string]
	InlineBool     util.Resolvable[context.FieldContext[M], bool]
	SuffixIconObj  util.Resolvable[context.FieldContext[M], *icon.Icon]
	PrefixIconObj  util.Resolvable[context.FieldContext[M], *icon.Icon]
}

func NewFormInput[M any](name string) *ResolvableInput[M, context.FieldContext[M]] {
	return &ResolvableInput[M, context.FieldContext[M]]{
		BaseResolvableFormField: *field.NewBaseResolvableFormField[M, context.FieldContext[M]](name),
		ActionFn: util.Resolvable[context.FieldContext[M], func()]{StaticValue: func() {
			logger.Assert("ActionFN not implemented for ConcreteInput. This is a bug. Please report it.")
		}, IsStatic: true},
	}
}

func (i *ResolvableInput[M, Context]) Resolve(context *context.FieldContext[M], withValidation bool) field.FormField {
	return &ConcreteInput{
		BaseConcreteFormField: i.BaseResolvableFormField.Resolve(context, withValidation),
		TextStr:               i.TextStr.Get(context),
		ActionFn:              i.ActionFn.Get(context),
		DescriptionStr:        i.DescriptionStr.Get(context),
		InlineBool:            i.InlineBool.Get(context),
		SuffixIconObj:         i.SuffixIconObj.Get(context),
		PrefixIconObj:         i.PrefixIconObj.Get(context),
	}
}

// func (i *ResolvableInput[M, Context]) Component(context *context.FieldContext[M]) templ.Component {
//	resolved := i.Resolve(context, false)
//	return resolved.Component()
// }

// Form hooks
func (i *ResolvableInput[M, Context]) AfterStateHydrated(fn func(state []string, ctx *context.FieldContext[M]) ([]string, error)) *ResolvableInput[M, Context] {
	i.AfterStateHydratedFn = fn
	return i

}

func (i *ResolvableInput[M, Context]) GetAfterStateHydrated() func(state []string, ctx *context.FieldContext[M]) ([]string, error) {
	return i.AfterStateHydratedFn
}

func (i *ResolvableInput[M, Context]) AfterStateUpdated(fn func(state []string, ctx *context.FieldContext[M]) ([]string, error)) *ResolvableInput[M, Context] {
	i.AfterStateUpdatedFn = fn
	return i
}

func (i *ResolvableInput[M, Context]) GetAfterStateUpdated() func(state []string, ctx *context.FieldContext[M]) ([]string, error) {
	return i.AfterStateUpdatedFn
}

// Setters
func (i *ResolvableInput[M, Context]) Label(label string) *ResolvableInput[M, Context] {
	util.SetFieldValue(&i.LabelStr, label)
	return i
}

func (i *ResolvableInput[M, Context]) LabelFn(label func(ctx *context.FieldContext[M]) string) *ResolvableInput[M, Context] {
	util.SetFieldValue(&i.LabelStr, label)
	return i
}

func (i *ResolvableInput[M, Context]) DefaultValue(value string) *ResolvableInput[M, Context] {
	util.SetFieldValue(&i.DefaultValueArr, []string{value})
	return i
}

func (i *ResolvableInput[M, Context]) DefaultValueFn(value func(ctx *context.FieldContext[M]) string) *ResolvableInput[M, Context] {
	util.SetFieldValue(&i.DefaultValueArr, value)
	return i
}

func (i *ResolvableInput[M, Context]) Disabled() *ResolvableInput[M, Context] {
	util.SetFieldValue(&i.DisabledBool, true)
	return i
}

func (i *ResolvableInput[M, Context]) DisabledFn(value func(ctx *context.FieldContext[M]) bool) *ResolvableInput[M, Context] {
	util.SetFieldValue(&i.DisabledBool, value)
	return i
}

func (i *ResolvableInput[M, Context]) SuffixIcon(icon any) *ResolvableInput[M, Context] {
	util.SetFieldValue(&i.SuffixIconObj, icon)
	return i
}

func (i *ResolvableInput[M, Context]) SuffixIconFn(icon func(ctx *context.FieldContext[M]) string) *ResolvableInput[M, Context] {
	util.SetFieldValue(&i.SuffixIconObj, icon)
	return i
}

func (i *ResolvableInput[M, Context]) PrefixIcon(icon any) *ResolvableInput[M, Context] {
	util.SetFieldValue(&i.PrefixIconObj, icon)
	return i
}

func (i *ResolvableInput[M, Context]) PrefixIconFn(icon func(ctx *context.FieldContext[M]) string) *ResolvableInput[M, Context] {
	util.SetFieldValue(&i.PrefixIconObj, icon)
	return i
}

func (i *ResolvableInput[M, Context]) Attributes(attributes any) *ResolvableInput[M, Context] {
	util.SetFieldValue(&i.AttributesMap, attributes)
	return i
}

func (i *ResolvableInput[M, Context]) AttributesFn(attributes func(ctx *context.FieldContext[M]) map[string]any) *ResolvableInput[M, Context] {
	util.SetFieldValue(&i.AttributesMap, attributes)
	return i
}

func (i *ResolvableInput[M, Context]) Inline() *ResolvableInput[M, Context] {
	util.SetFieldValue(&i.InlineBool, true)
	return i
}

func (i *ResolvableInput[M, Context]) InlineFn(value func(ctx *context.FieldContext[M]) bool) *ResolvableInput[M, Context] {
	util.SetFieldValue(&i.InlineBool, value)
	return i
}

func (i *ResolvableInput[M, Context]) Rules(fns ...rules.ValidationCallback[M]) *ResolvableInput[M, Context] {
	i.ValidationRulesFn = fns
	return i
}

func (i *ResolvableInput[M, Context]) Live() *ResolvableInput[M, Context] {
	util.SetFieldValue(&i.BaseResolvableFormField.LiveBool, true)
	return i
}

func (i *ResolvableInput[M, Context]) LiveFn(value func(ctx *context.FieldContext[M]) bool) *ResolvableInput[M, Context] {
	util.SetFieldValue(&i.BaseResolvableFormField.LiveBool, value)
	return i
}

func (i *ResolvableInput[M, Context]) Debounce(debounce any) *ResolvableInput[M, Context] {
	util.SetFieldValue(&i.BaseResolvableFormField.DebounceStr, debounce)
	return i
}

func (i *ResolvableInput[M, Context]) DebounceFn(debounce func(ctx *context.FieldContext[M]) string) *ResolvableInput[M, Context] {
	util.SetFieldValue(&i.BaseResolvableFormField.DebounceStr, debounce)
	return i
}

func (i *ResolvableInput[M, Context]) Required() *ResolvableInput[M, Context] {
	i.RequiredBool = util.Resolvable[context.FieldContext[M], bool]{StaticValue: true, IsStatic: true}
	i.ValidationRulesFn = append(i.ValidationRulesFn, rules.Required[M]())
	return i
}

// Interface Setters

func (i *ResolvableInput[M, Context]) ISetDefaultValue(value []string) {
	i.DefaultValueArr = util.Resolvable[context.FieldContext[M], []string]{StaticValue: value, IsStatic: true}
}

func (i *ResolvableInput[M, Context]) ISetDisabled(value bool) {
	i.DisabledBool = util.Resolvable[context.FieldContext[M], bool]{StaticValue: value, IsStatic: true}
}

func (i *ResolvableInput[M, Context]) ISetPrefixKey(value string) {
	i.Name = value + "+" + i.Name
}

// Getters

// Copy

func (i *ResolvableInput[M, Context]) Copy() field.ResolvableFormField[context.FieldContext[M]] {
	return &ResolvableInput[M, context.FieldContext[M]]{
		BaseResolvableFormField: i.BaseResolvableFormField.Copy(),
		TextStr:                 i.TextStr,
		ActionFn:                i.ActionFn,
		DescriptionStr:          i.DescriptionStr,
		InlineBool:              i.InlineBool,
		SuffixIconObj:           i.SuffixIconObj,
		PrefixIconObj:           i.PrefixIconObj,
	}
}
