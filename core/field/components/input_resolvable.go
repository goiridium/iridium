package components

import (
	"github.com/iridiumgo/iridium-icons/icon"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/components/config"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/rules"
	"github.com/iridiumgo/iridium/core/traits"
	"github.com/iridiumgo/iridium/core/util"
)

type InputResolvable[T any] struct {
	field.BaseFormFieldResolvable[T]
	TypeStr          util.Resolvable[*context.FieldContext[T], string]
	ModeStr          util.Resolvable[*context.FieldContext[T], string]
	NumericStepInt   util.Resolvable[*context.FieldContext[T], int]
	AutoCompleteBool util.Resolvable[*context.FieldContext[T], bool]
	TextStr          util.Resolvable[*context.FieldContext[T], string]
	ActionFn         util.Resolvable[*context.FieldContext[T], func()]
	DescriptionStr   util.Resolvable[*context.FieldContext[T], string]
	InlineBool       util.Resolvable[*context.FieldContext[T], bool]
	PostfixIconObj   util.Resolvable[*context.FieldContext[T], *icon.Icon]
	PrefixIconObj    util.Resolvable[*context.FieldContext[T], *icon.Icon]
}

func NewInputResolvable[T any](name string) *InputResolvable[T] {
	return &InputResolvable[T]{
		BaseFormFieldResolvable: *field.NewBaseFormFieldResolvable[T](name),
		ActionFn: util.Resolvable[*context.FieldContext[T], func()]{StaticValue: func() {
			logger.Assert("ActionFN not implemented for InputConcrete. This is a bug. Please report it.")
		}, IsStatic: true},
		TypeStr: util.Resolvable[*context.FieldContext[T], string]{StaticValue: config.TextInputType.String(), IsStatic: true},
		ModeStr: util.Resolvable[*context.FieldContext[T], string]{StaticValue: config.NoneInputMode.String(), IsStatic: true},
	}
}

// Setters
func (i *InputResolvable[T]) Label(label string) *InputResolvable[T] {
	util.SetFieldValue(&i.LabelStr, label)
	return i
}

func (i *InputResolvable[T]) LabelFn(label func(ctx *context.FieldContext[T]) string) *InputResolvable[T] {
	util.SetFieldValue(&i.LabelStr, label)
	return i
}

func (i *InputResolvable[T]) DefaultValue(value string) *InputResolvable[T] {
	util.SetFieldValue(&i.DefaultValueArr, []string{value})
	return i
}

func (i *InputResolvable[T]) DefaultValueFn(value func(ctx *context.FieldContext[T]) string) *InputResolvable[T] {
	util.SetFieldValue(&i.DefaultValueArr, value)
	return i
}

func (i *InputResolvable[T]) Disabled() *InputResolvable[T] {
	util.SetFieldValue(&i.DisabledBool, true)
	return i
}

func (i *InputResolvable[T]) DisabledFn(value func(ctx *context.FieldContext[T]) bool) *InputResolvable[T] {
	util.SetFieldValue(&i.DisabledBool, value)
	return i
}

func (i *InputResolvable[T]) PostfixIcon(icon any) *InputResolvable[T] {
	util.SetFieldValue(&i.PostfixIconObj, icon)
	return i
}

func (i *InputResolvable[T]) SuffixIconFn(icon func(ctx *context.FieldContext[T]) string) *InputResolvable[T] {
	util.SetFieldValue(&i.PostfixIconObj, icon)
	return i
}

func (i *InputResolvable[T]) PrefixIcon(icon any) *InputResolvable[T] {
	util.SetFieldValue(&i.PrefixIconObj, icon)
	return i
}

func (i *InputResolvable[T]) PrefixIconFn(icon func(ctx *context.FieldContext[T]) string) *InputResolvable[T] {
	util.SetFieldValue(&i.PrefixIconObj, icon)
	return i
}

func (i *InputResolvable[T]) Attributes(attributes any) *InputResolvable[T] {
	util.SetFieldValue(&i.AttributesMap, attributes)
	return i
}

func (i *InputResolvable[T]) AttributesFn(attributes func(ctx *context.FieldContext[T]) map[string]any) *InputResolvable[T] {
	util.SetFieldValue(&i.AttributesMap, attributes)
	return i
}

func (i *InputResolvable[T]) Inline() *InputResolvable[T] {
	util.SetFieldValue(&i.InlineBool, true)
	return i
}

func (i *InputResolvable[T]) InlineFn(value func(ctx *context.FieldContext[T]) bool) *InputResolvable[T] {
	util.SetFieldValue(&i.InlineBool, value)
	return i
}

func (i *InputResolvable[T]) Rules(fns ...rules.ValidationCallback[T]) *InputResolvable[T] {
	i.ValidationRulesFn = fns
	return i
}

func (i *InputResolvable[T]) Live() *InputResolvable[T] {
	util.SetFieldValue(&i.BaseFormFieldResolvable.LiveBool, true)
	return i
}

func (i *InputResolvable[T]) LiveFn(value func(ctx *context.FieldContext[T]) bool) *InputResolvable[T] {
	util.SetFieldValue(&i.BaseFormFieldResolvable.LiveBool, value)
	return i
}

func (i *InputResolvable[T]) Debounce(debounce any) *InputResolvable[T] {
	util.SetFieldValue(&i.BaseFormFieldResolvable.DebounceStr, debounce)
	return i
}

func (i *InputResolvable[T]) DebounceFn(debounce func(ctx *context.FieldContext[T]) string) *InputResolvable[T] {
	util.SetFieldValue(&i.BaseFormFieldResolvable.DebounceStr, debounce)
	return i
}

func (i *InputResolvable[T]) Required() *InputResolvable[T] {
	i.RequiredBool = util.Resolvable[*context.FieldContext[T], bool]{StaticValue: true, IsStatic: true}
	i.ValidationRulesFn = append(i.ValidationRulesFn, rules.Required[T]())
	return i
}

func (i *InputResolvable[T]) Email() *InputResolvable[T] {
	util.SetFieldValue(&i.TypeStr, config.EmailInputType.String())
	return i
}

func (i *InputResolvable[T]) Password() *InputResolvable[T] {
	util.SetFieldValue(&i.TypeStr, config.PasswordInputType.String())
	return i
}

func (i *InputResolvable[T]) Text() *InputResolvable[T] {
	util.SetFieldValue(&i.TypeStr, config.TextInputType.String())
	return i
}

func (i *InputResolvable[T]) Number() *InputResolvable[T] {
	util.SetFieldValue(&i.TypeStr, config.NumberInputType.String())
	return i
}

func (i *InputResolvable[T]) NumericStep(step int) *InputResolvable[T] {
	util.SetFieldValue(&i.NumericStepInt, step)
	return i
}

func (i *InputResolvable[T]) NumericStepFn(step func(ctx *context.FieldContext[T]) int) *InputResolvable[T] {
	util.SetFieldValue(&i.NumericStepInt, step)
	return i
}

func (i *InputResolvable[T]) AutoComplete() *InputResolvable[T] {
	util.SetFieldValue(&i.AutoCompleteBool, true)
	return i
}

func (i *InputResolvable[T]) AutoCompleteFn(value func(ctx *context.FieldContext[T]) bool) *InputResolvable[T] {
	util.SetFieldValue(&i.AutoCompleteBool, value)
	return i
}

func (i *InputResolvable[T]) Telephone() *InputResolvable[T] {
	util.SetFieldValue(&i.TypeStr, config.TelephoneInputType.String())
	return i
}

func (i *InputResolvable[T]) URL() *InputResolvable[T] {
	util.SetFieldValue(&i.TypeStr, config.URLInputType.String())
	return i
}

func (i *InputResolvable[T]) TypeFn(fn func(ctx *context.FieldContext[T]) string) *InputResolvable[T] {
	util.SetFieldValue(&i.TypeStr, fn)
	return i
}

func (i *InputResolvable[T]) ModeNone() *InputResolvable[T] {
	util.SetFieldValue(&i.ModeStr, config.NoneInputMode.String())
	return i
}

func (i *InputResolvable[T]) ModeText() *InputResolvable[T] {
	util.SetFieldValue(&i.ModeStr, config.TextInputMode.String())
	return i
}

func (i *InputResolvable[T]) ModeDecimal() *InputResolvable[T] {
	util.SetFieldValue(&i.ModeStr, config.DecimalInputMode.String())
	return i
}

func (i *InputResolvable[T]) ModeNumeric() *InputResolvable[T] {
	util.SetFieldValue(&i.ModeStr, config.NumericInputMode.String())
	return i
}

func (i *InputResolvable[T]) ModeTelephone() *InputResolvable[T] {
	util.SetFieldValue(&i.ModeStr, config.TelephoneInputMode.String())
	return i
}

func (i *InputResolvable[T]) ModeSearch() *InputResolvable[T] {
	util.SetFieldValue(&i.ModeStr, config.SearchInputMode.String())
	return i
}

func (i *InputResolvable[T]) ModeEmail() *InputResolvable[T] {
	util.SetFieldValue(&i.ModeStr, config.EmailInputMode.String())
	return i
}

func (i *InputResolvable[T]) ModeURL() *InputResolvable[T] {
	util.SetFieldValue(&i.ModeStr, config.URLInputMode.String())
	return i
}

func (i *InputResolvable[T]) ModeFn(fn func(ctx *context.FieldContext[T]) string) *InputResolvable[T] {
	util.SetFieldValue(&i.ModeStr, fn)
	return i
}

// Form hooks
func (i *InputResolvable[T]) AfterStateHydrated(fn func(state []string, ctx *context.FieldContext[T]) ([]string, error)) *InputResolvable[T] {
	i.AfterStateHydratedFn = fn
	return i

}

func (i *InputResolvable[T]) GetAfterStateHydrated() func(state []string, ctx *context.FieldContext[T]) ([]string, error) {
	return i.AfterStateHydratedFn
}

func (i *InputResolvable[T]) AfterStateUpdated(fn func(state []string, ctx *context.FieldContext[T]) ([]string, error)) *InputResolvable[T] {
	i.AfterStateUpdatedFn = fn
	return i
}

func (i *InputResolvable[T]) GetAfterStateUpdated() func(state []string, ctx *context.FieldContext[T]) ([]string, error) {
	return i.AfterStateUpdatedFn
}

func (rg *InputResolvable[T]) GetActions() []traits.Action[T] {
	return make([]traits.Action[T], 0)
}

// Interface Setters

func (i *InputResolvable[T]) ISetDefaultValue(value []string) {
	i.DefaultValueArr = util.Resolvable[*context.FieldContext[T], []string]{StaticValue: value, IsStatic: true}
}

func (i *InputResolvable[T]) ISetDisabled(value bool) {
	i.DisabledBool = util.Resolvable[*context.FieldContext[T], bool]{StaticValue: value, IsStatic: true}
}

func (i *InputResolvable[T]) ISetPrefixKey(value string) {
	i.Name = value + "+" + i.Name
}

// Copy
func (i *InputResolvable[T]) Resolve(ctx *context.FieldContext[T]) field.IFormField {
	return bootstrap.MustResolveConcreteWithContext[*InputResolvable[T], *InputConcrete, *context.FieldContext[T]](
		ctx, resolvers.InputResolver, i,
	)
}

func (i *InputResolvable[T]) Copy() field.IFormFieldResolvable[T] {
	return &InputResolvable[T]{
		BaseFormFieldResolvable: i.BaseFormFieldResolvable.Copy(),
		TextStr:                 i.TextStr,
		ActionFn:                i.ActionFn,
		DescriptionStr:          i.DescriptionStr,
		InlineBool:              i.InlineBool,
		PostfixIconObj:          i.PostfixIconObj,
		PrefixIconObj:           i.PrefixIconObj,
		TypeStr:                 i.TypeStr,
		ModeStr:                 i.ModeStr,
		NumericStepInt:          i.NumericStepInt,
		AutoCompleteBool:        i.AutoCompleteBool,
	}
}
