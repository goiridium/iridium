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

type InputResolvable[Context context.CustomContext] struct {
	field.BaseFormFieldResolvable[Context]
	TextStr        util.Resolvable[Context, string]
	ActionFn       util.Resolvable[Context, func()]
	DescriptionStr util.Resolvable[Context, string]
	InlineBool     util.Resolvable[Context, bool]
	SuffixIconObj  util.Resolvable[Context, *icon.Icon]
	PrefixIconObj  util.Resolvable[Context, *icon.Icon]
	resolver       bootstrap.ResolvableFunc
}

func (i *InputResolvable[Context]) ResolveConcrete(context bootstrap.IContext) bootstrap.IConcrete {
	return &InputConcrete{}
}

func NewInputResolvable[Context context.CustomContext](name string) *InputResolvable[Context] {
	return &InputResolvable[Context]{
		BaseFormFieldResolvable: *field.NewBaseFormFieldResolvable[Context](name),
		ActionFn: util.Resolvable[Context, func()]{StaticValue: func() {
			logger.Assert("ActionFN not implemented for InputConcrete. This is a bug. Please report it.")
		}, IsStatic: true},
	}
}

// Form hooks
func (i *InputResolvable[Context]) AfterStateHydrated(fn func(state []string, ctx Context) ([]string, error)) *InputResolvable[Context] {
	i.AfterStateHydratedFn = fn
	return i

}

func (i *InputResolvable[Context]) GetAfterStateHydrated() func(state []string, ctx Context) ([]string, error) {
	return i.AfterStateHydratedFn
}

func (i *InputResolvable[Context]) AfterStateUpdated(fn func(state []string, ctx Context) ([]string, error)) *InputResolvable[Context] {
	i.AfterStateUpdatedFn = fn
	return i
}

func (i *InputResolvable[Context]) GetAfterStateUpdated() func(state []string, ctx Context) ([]string, error) {
	return i.AfterStateUpdatedFn
}

// Setters
func (i *InputResolvable[Context]) Label(label string) *InputResolvable[Context] {
	util.SetFieldValue(&i.LabelStr, label)
	return i
}

func (i *InputResolvable[Context]) LabelFn(label func(ctx *Context) string) *InputResolvable[Context] {
	util.SetFieldValue(&i.LabelStr, label)
	return i
}

func (i *InputResolvable[Context]) DefaultValue(value string) *InputResolvable[Context] {
	util.SetFieldValue(&i.DefaultValueArr, []string{value})
	return i
}

func (i *InputResolvable[Context]) DefaultValueFn(value func(ctx *Context) string) *InputResolvable[Context] {
	util.SetFieldValue(&i.DefaultValueArr, value)
	return i
}

func (i *InputResolvable[Context]) Disabled() *InputResolvable[Context] {
	util.SetFieldValue(&i.DisabledBool, true)
	return i
}

func (i *InputResolvable[Context]) DisabledFn(value func(ctx *Context) bool) *InputResolvable[Context] {
	util.SetFieldValue(&i.DisabledBool, value)
	return i
}

func (i *InputResolvable[Context]) SuffixIcon(icon any) *InputResolvable[Context] {
	util.SetFieldValue(&i.SuffixIconObj, icon)
	return i
}

func (i *InputResolvable[Context]) SuffixIconFn(icon func(ctx *Context) string) *InputResolvable[Context] {
	util.SetFieldValue(&i.SuffixIconObj, icon)
	return i
}

func (i *InputResolvable[Context]) PrefixIcon(icon any) *InputResolvable[Context] {
	util.SetFieldValue(&i.PrefixIconObj, icon)
	return i
}

func (i *InputResolvable[Context]) PrefixIconFn(icon func(ctx *Context) string) *InputResolvable[Context] {
	util.SetFieldValue(&i.PrefixIconObj, icon)
	return i
}

func (i *InputResolvable[Context]) Attributes(attributes any) *InputResolvable[Context] {
	util.SetFieldValue(&i.AttributesMap, attributes)
	return i
}

func (i *InputResolvable[Context]) AttributesFn(attributes func(ctx *Context) map[string]any) *InputResolvable[Context] {
	util.SetFieldValue(&i.AttributesMap, attributes)
	return i
}

func (i *InputResolvable[Context]) Inline() *InputResolvable[Context] {
	util.SetFieldValue(&i.InlineBool, true)
	return i
}

func (i *InputResolvable[Context]) InlineFn(value func(ctx *Context) bool) *InputResolvable[Context] {
	util.SetFieldValue(&i.InlineBool, value)
	return i
}

func (i *InputResolvable[Context]) Rules(fns ...rules.ValidationCallback[Context]) *InputResolvable[Context] {
	i.ValidationRulesFn = fns
	return i
}

func (i *InputResolvable[Context]) Live() *InputResolvable[Context] {
	util.SetFieldValue(&i.BaseFormFieldResolvable.LiveBool, true)
	return i
}

func (i *InputResolvable[Context]) LiveFn(value func(ctx *Context) bool) *InputResolvable[Context] {
	util.SetFieldValue(&i.BaseFormFieldResolvable.LiveBool, value)
	return i
}

func (i *InputResolvable[Context]) Debounce(debounce any) *InputResolvable[Context] {
	util.SetFieldValue(&i.BaseFormFieldResolvable.DebounceStr, debounce)
	return i
}

func (i *InputResolvable[Context]) DebounceFn(debounce func(ctx *Context) string) *InputResolvable[Context] {
	util.SetFieldValue(&i.BaseFormFieldResolvable.DebounceStr, debounce)
	return i
}

func (i *InputResolvable[Context]) Required() *InputResolvable[Context] {
	i.RequiredBool = util.Resolvable[Context, bool]{StaticValue: true, IsStatic: true}
	i.ValidationRulesFn = append(i.ValidationRulesFn, rules.Required[Context]())
	return i
}

// Interface Setters

func (i *InputResolvable[Context]) ISetDefaultValue(value []string) {
	i.DefaultValueArr = util.Resolvable[Context, []string]{StaticValue: value, IsStatic: true}
}

func (i *InputResolvable[Context]) ISetDisabled(value bool) {
	i.DisabledBool = util.Resolvable[Context, bool]{StaticValue: value, IsStatic: true}
}

func (i *InputResolvable[Context]) ISetPrefixKey(value string) {
	i.Name = value + "+" + i.Name
}

// Getters

// Copy

func (i *InputResolvable[Context]) Resolve(ctx Context) field.IFormField {
	return bootstrap.ResolveToConcreteSafe[*InputResolvable[Context], *InputConcrete](
		ctx.GetWriter(), ctx.GetRequest(), "input_resolver", i,
	)
}

func (i *InputResolvable[Context]) Copy() field.IFormFieldResolvable[Context] {
	return &InputResolvable[Context]{
		BaseFormFieldResolvable: i.BaseFormFieldResolvable.Copy(),
		TextStr:                 i.TextStr,
		ActionFn:                i.ActionFn,
		DescriptionStr:          i.DescriptionStr,
		InlineBool:              i.InlineBool,
		SuffixIconObj:           i.SuffixIconObj,
		PrefixIconObj:           i.PrefixIconObj,
	}
}
