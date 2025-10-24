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

func (ir *InputResolvable[T]) ColumnSpanFull() *InputResolvable[T] {
	util.SetFieldValue(&ir.ColumnSpanMap, map[string]int{
		"xs": 4,
		"sm": 4,
		"md": 4,
		"lg": 4,
		"xl": 4,
	})
	return ir
}

func (ir *InputResolvable[T]) Label(label string) *InputResolvable[T] {
	util.SetFieldValue(&ir.LabelStr, label)
	return ir
}

func (ir *InputResolvable[T]) LabelFn(label func(ctx *context.FieldContext[T]) string) *InputResolvable[T] {
	util.SetFieldValue(&ir.LabelStr, label)
	return ir
}

func (ir *InputResolvable[T]) DefaultValue(value string) *InputResolvable[T] {
	util.SetFieldValue(&ir.DefaultValueArr, []string{value})
	return ir
}

func (ir *InputResolvable[T]) DefaultValueFn(value func(ctx *context.FieldContext[T]) string) *InputResolvable[T] {
	util.SetFieldValue(&ir.DefaultValueArr, value)
	return ir
}

func (ir *InputResolvable[T]) Disabled() *InputResolvable[T] {
	util.SetFieldValue(&ir.DisabledBool, true)
	return ir
}

func (ir *InputResolvable[T]) DisabledFn(value func(ctx *context.FieldContext[T]) bool) *InputResolvable[T] {
	util.SetFieldValue(&ir.DisabledBool, value)
	return ir
}

func (ir *InputResolvable[T]) PostfixIcon(icon any) *InputResolvable[T] {
	util.SetFieldValue(&ir.PostfixIconObj, icon)
	return ir
}

func (ir *InputResolvable[T]) SuffixIconFn(icon func(ctx *context.FieldContext[T]) string) *InputResolvable[T] {
	util.SetFieldValue(&ir.PostfixIconObj, icon)
	return ir
}

func (ir *InputResolvable[T]) PrefixIcon(icon any) *InputResolvable[T] {
	util.SetFieldValue(&ir.PrefixIconObj, icon)
	return ir
}

func (ir *InputResolvable[T]) PrefixIconFn(icon func(ctx *context.FieldContext[T]) string) *InputResolvable[T] {
	util.SetFieldValue(&ir.PrefixIconObj, icon)
	return ir
}

func (ir *InputResolvable[T]) Attributes(attributes any) *InputResolvable[T] {
	util.SetFieldValue(&ir.AttributesMap, attributes)
	return ir
}

func (ir *InputResolvable[T]) AttributesFn(attributes func(ctx *context.FieldContext[T]) map[string]any) *InputResolvable[T] {
	util.SetFieldValue(&ir.AttributesMap, attributes)
	return ir
}

func (ir *InputResolvable[T]) Inline() *InputResolvable[T] {
	util.SetFieldValue(&ir.InlineBool, true)
	return ir
}

func (ir *InputResolvable[T]) InlineFn(value func(ctx *context.FieldContext[T]) bool) *InputResolvable[T] {
	util.SetFieldValue(&ir.InlineBool, value)
	return ir
}

func (ir *InputResolvable[T]) Rules(fns ...rules.ValidationCallback[T]) *InputResolvable[T] {
	ir.ValidationRulesFn = fns
	return ir
}

func (ir *InputResolvable[T]) Live() *InputResolvable[T] {
	util.SetFieldValue(&ir.BaseFormFieldResolvable.LiveBool, true)
	return ir
}

func (ir *InputResolvable[T]) LiveFn(value func(ctx *context.FieldContext[T]) bool) *InputResolvable[T] {
	util.SetFieldValue(&ir.BaseFormFieldResolvable.LiveBool, value)
	return ir
}

func (ir *InputResolvable[T]) Debounce(debounce any) *InputResolvable[T] {
	util.SetFieldValue(&ir.BaseFormFieldResolvable.DebounceStr, debounce)
	return ir
}

func (ir *InputResolvable[T]) DebounceFn(debounce func(ctx *context.FieldContext[T]) string) *InputResolvable[T] {
	util.SetFieldValue(&ir.BaseFormFieldResolvable.DebounceStr, debounce)
	return ir
}

func (ir *InputResolvable[T]) Required() *InputResolvable[T] {
	ir.RequiredBool = util.Resolvable[*context.FieldContext[T], bool]{StaticValue: true, IsStatic: true}
	ir.ValidationRulesFn = append(ir.ValidationRulesFn, rules.Required[T]())
	return ir
}

func (ir *InputResolvable[T]) Email() *InputResolvable[T] {
	util.SetFieldValue(&ir.TypeStr, config.EmailInputType.String())
	return ir
}

func (ir *InputResolvable[T]) Password() *InputResolvable[T] {
	util.SetFieldValue(&ir.TypeStr, config.PasswordInputType.String())
	return ir
}

func (ir *InputResolvable[T]) Text() *InputResolvable[T] {
	util.SetFieldValue(&ir.TypeStr, config.TextInputType.String())
	return ir
}

func (ir *InputResolvable[T]) Number() *InputResolvable[T] {
	util.SetFieldValue(&ir.TypeStr, config.NumberInputType.String())
	return ir
}

func (ir *InputResolvable[T]) NumericStep(step int) *InputResolvable[T] {
	util.SetFieldValue(&ir.NumericStepInt, step)
	return ir
}

func (ir *InputResolvable[T]) NumericStepFn(step func(ctx *context.FieldContext[T]) int) *InputResolvable[T] {
	util.SetFieldValue(&ir.NumericStepInt, step)
	return ir
}

func (ir *InputResolvable[T]) AutoComplete() *InputResolvable[T] {
	util.SetFieldValue(&ir.AutoCompleteBool, true)
	return ir
}

func (ir *InputResolvable[T]) AutoCompleteFn(value func(ctx *context.FieldContext[T]) bool) *InputResolvable[T] {
	util.SetFieldValue(&ir.AutoCompleteBool, value)
	return ir
}

func (ir *InputResolvable[T]) Telephone() *InputResolvable[T] {
	util.SetFieldValue(&ir.TypeStr, config.TelephoneInputType.String())
	return ir
}

func (ir *InputResolvable[T]) URL() *InputResolvable[T] {
	util.SetFieldValue(&ir.TypeStr, config.URLInputType.String())
	return ir
}

func (ir *InputResolvable[T]) TypeFn(fn func(ctx *context.FieldContext[T]) string) *InputResolvable[T] {
	util.SetFieldValue(&ir.TypeStr, fn)
	return ir
}

func (ir *InputResolvable[T]) ModeNone() *InputResolvable[T] {
	util.SetFieldValue(&ir.ModeStr, config.NoneInputMode.String())
	return ir
}

func (ir *InputResolvable[T]) ModeText() *InputResolvable[T] {
	util.SetFieldValue(&ir.ModeStr, config.TextInputMode.String())
	return ir
}

func (ir *InputResolvable[T]) ModeDecimal() *InputResolvable[T] {
	util.SetFieldValue(&ir.ModeStr, config.DecimalInputMode.String())
	return ir
}

func (ir *InputResolvable[T]) ModeNumeric() *InputResolvable[T] {
	util.SetFieldValue(&ir.ModeStr, config.NumericInputMode.String())
	return ir
}

func (ir *InputResolvable[T]) ModeTelephone() *InputResolvable[T] {
	util.SetFieldValue(&ir.ModeStr, config.TelephoneInputMode.String())
	return ir
}

func (ir *InputResolvable[T]) ModeSearch() *InputResolvable[T] {
	util.SetFieldValue(&ir.ModeStr, config.SearchInputMode.String())
	return ir
}

func (ir *InputResolvable[T]) ModeEmail() *InputResolvable[T] {
	util.SetFieldValue(&ir.ModeStr, config.EmailInputMode.String())
	return ir
}

func (ir *InputResolvable[T]) ModeURL() *InputResolvable[T] {
	util.SetFieldValue(&ir.ModeStr, config.URLInputMode.String())
	return ir
}

func (ir *InputResolvable[T]) ModeFn(fn func(ctx *context.FieldContext[T]) string) *InputResolvable[T] {
	util.SetFieldValue(&ir.ModeStr, fn)
	return ir
}

// Form hooks
func (ir *InputResolvable[T]) AfterStateHydrated(fn func(state []string, ctx *context.FieldContext[T]) ([]string, error)) *InputResolvable[T] {
	ir.AfterStateHydratedFn = fn
	return ir

}

func (ir *InputResolvable[T]) GetAfterStateHydrated() func(state []string, ctx *context.FieldContext[T]) ([]string, error) {
	return ir.AfterStateHydratedFn
}

func (ir *InputResolvable[T]) AfterStateUpdated(fn func(state []string, ctx *context.FieldContext[T]) ([]string, error)) *InputResolvable[T] {
	ir.AfterStateUpdatedFn = fn
	return ir
}

func (ir *InputResolvable[T]) GetAfterStateUpdated() func(state []string, ctx *context.FieldContext[T]) ([]string, error) {
	return ir.AfterStateUpdatedFn
}

func (ir *InputResolvable[T]) GetActions() []traits.Action[T] {
	return make([]traits.Action[T], 0)
}

// Interface Setters

func (ir *InputResolvable[T]) ISetDefaultValue(value []string) {
	ir.DefaultValueArr = util.Resolvable[*context.FieldContext[T], []string]{StaticValue: value, IsStatic: true}
}

func (ir *InputResolvable[T]) ISetDisabled(value bool) {
	ir.DisabledBool = util.Resolvable[*context.FieldContext[T], bool]{StaticValue: value, IsStatic: true}
}

func (ir *InputResolvable[T]) ISetPrefixKey(value string) {
	ir.Name = value + "+" + ir.Name
}

// Copy
func (ir *InputResolvable[T]) Resolve(ctx *context.FieldContext[T]) field.IFormField {
	return bootstrap.MustResolveConcreteWithContext[*InputResolvable[T], *InputConcrete, *context.FieldContext[T]](
		ctx, resolvers.InputResolver, ir,
	)
}

func (ir *InputResolvable[T]) Copy() field.IFormFieldResolvable[T] {
	return &InputResolvable[T]{
		BaseFormFieldResolvable: ir.BaseFormFieldResolvable.Copy(),
		TextStr:                 ir.TextStr,
		ActionFn:                ir.ActionFn,
		DescriptionStr:          ir.DescriptionStr,
		InlineBool:              ir.InlineBool,
		PostfixIconObj:          ir.PostfixIconObj,
		PrefixIconObj:           ir.PrefixIconObj,
		TypeStr:                 ir.TypeStr,
		ModeStr:                 ir.ModeStr,
		NumericStepInt:          ir.NumericStepInt,
		AutoCompleteBool:        ir.AutoCompleteBool,
	}
}
