package components

import (
	"github.com/a-h/templ"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/field"
	"github.com/asosick/iridium/core/logger"
	"github.com/asosick/iridium/core/rules"
	"github.com/asosick/iridium/core/util"
)

type ResolvableInput[M any, Context context.FieldContext[M]] struct {
	field.BaseResolvableFormField[M, context.FieldContext[M]]
	Text_        util.Resolvable[context.FieldContext[M], string]
	Action_      util.Resolvable[context.FieldContext[M], func()]
	Description_ util.Resolvable[context.FieldContext[M], string]
	Inline       util.Resolvable[context.FieldContext[M], bool]
	SuffixIcon   util.Resolvable[context.FieldContext[M], string]
	PrefixIcon   util.Resolvable[context.FieldContext[M], string]
}

func (i *ResolvableInput[M, Context]) AfterStateHydrated(fn func(state []string, ctx *context.FieldContext[M]) ([]string, error)) {
	//TODO implement me
	panic("implement me")
}

func (i *ResolvableInput[M, Context]) AfterStateUpdated(fn func(state []string, ctx *context.FieldContext[M]) ([]string, error)) {
	i.AfterStateUpdated_ = fn
}

func (i *ResolvableInput[M, Context]) SetAfterStateUpdatedFn(fn func(state []string, ctx *context.FieldContext[M]) ([]string, error)) *ResolvableInput[M, Context] {
	i.AfterStateUpdated_ = fn
	return i
}

func (i *ResolvableInput[M, Context]) GetAfterStateUpdated() func(state []string, ctx *context.FieldContext[M]) ([]string, error) {
	return i.AfterStateUpdated_
}

//func (i *ResolvableInput[M, Context]) AfterStateUpdated(state []string, ctx *Context) ([]string, error) {
//	//TODO implement me
//	panic("implement me")
//}
//
//func (i *ResolvableInput[M, Context]) AfterStateDehydrated(state []string, ctx *Context) ([]string, error) {
//	//TODO implement me
//	panic("implement me")
//}

func NewFormInput[M any](name string) *ResolvableInput[M, context.FieldContext[M]] {
	return &ResolvableInput[M, context.FieldContext[M]]{
		BaseResolvableFormField: field.BaseResolvableFormField[M, context.FieldContext[M]]{
			BaseResolvableField: field.BaseResolvableField[M, context.FieldContext[M]]{
				Name:  name,
				Label: util.Resolvable[context.FieldContext[M], string]{StaticValue: name, IsStatic: true},
				AfterStateHydrated_: func(state []string, ctx *context.FieldContext[M]) ([]string, error) {
					return state, nil
				},
				AfterStateUpdated_: func(state []string, ctx *context.FieldContext[M]) ([]string, error) {
					logger.Warn("AfterStateUpdated not implemented for FormInput")
					return state, nil
				},
			},
		},
	}
}

func (i *ResolvableInput[M, Context]) Resolve(context *context.FieldContext[M], withValidation bool) field.FormField {
	return &ConcreteInput{
		BaseConcreteFormField: i.BaseResolvableFormField.Resolve(context, withValidation),
		Text_:                 i.Text_.Get(context),
		Action_:               i.Action_.Get(context),
		Description_:          i.Description_.Get(context),
		Inline:                i.Inline.Get(context),
		SuffixIcon:            i.SuffixIcon.Get(context),
		PrefixIcon:            i.PrefixIcon.Get(context),
	}
}

func (i *ResolvableInput[M, Context]) Component(context *context.FieldContext[M]) templ.Component {
	resolved := i.Resolve(context, false)
	return resolved.Component()
}

func (i *ResolvableInput[M, Context]) SetLabel(label string) *ResolvableInput[M, Context] {
	util.SetFieldValue(&i.Label, label)
	return i
}

func (i *ResolvableInput[M, Context]) SetLabelFn(label func(ctx *context.FieldContext[M]) string) *ResolvableInput[M, Context] {
	util.SetFieldValue(&i.Label, label)
	return i
}

func (i *ResolvableInput[M, Context]) SetDefaultValue(value string) *ResolvableInput[M, Context] {
	util.SetFieldValue(&i.DefaultValue, value)
	return i
}

func (i *ResolvableInput[M, Context]) SetDefaultValueFn(fn func(ctx *Context) string) *ResolvableInput[M, Context] {
	util.SetFieldValue(&i.DefaultValue, func(ctx *Context) []string {
		return []string{fn(ctx)}
	})
	return i
}

func (i *ResolvableInput[M, Context]) SetAfterStateHydratedFn(fn func(state []string, ctx *context.FieldContext[M]) ([]string, error)) *ResolvableInput[M, Context] {
	i.AfterStateHydrated_ = fn
	return i
}

func (i *ResolvableInput[M, Context]) GetAfterStateHydrated() func(state []string, ctx *context.FieldContext[M]) ([]string, error) {
	return i.AfterStateHydrated_
}

func (i *ResolvableInput[M, Context]) SetDisabled(value any) *ResolvableInput[M, Context] {
	util.SetFieldValue(&i.Disabled, value)
	return i
}

func (i *ResolvableInput[M, Context]) SetSuffixIcon(icon any) *ResolvableInput[M, Context] {
	util.SetFieldValue(&i.SuffixIcon, icon)
	return i
}

func (i *ResolvableInput[M, Context]) SetPrefixIcon(icon any) *ResolvableInput[M, Context] {
	util.SetFieldValue(&i.PrefixIcon, icon)
	return i
}

func (i *ResolvableInput[M, Context]) SetAttributes(attributes any) *ResolvableInput[M, Context] {
	util.SetFieldValue(&i.Attributes, attributes)
	return i
}

func (i *ResolvableInput[M, Context]) SetInline(inline any) *ResolvableInput[M, Context] {
	util.SetFieldValue(&i.Inline, inline)
	return i
}

func (i *ResolvableInput[M, Context]) SetRules(fns ...rules.ValidationCallback[M]) *ResolvableInput[M, Context] {
	i.ValidationFuncs = fns
	return i
}

func (i *ResolvableInput[M, Context]) Required() *ResolvableInput[M, Context] {
	i.ValidationFuncs = append(i.ValidationFuncs, rules.Required[M]())
	return i
}

func (i *ResolvableInput[M, Context]) ISetDefaultValue(value []string) {
	i.DefaultValue = util.Resolvable[context.FieldContext[M], []string]{StaticValue: value, IsStatic: true}
}

func (i *ResolvableInput[M, Context]) ISetDisabled(value bool) {
	i.Disabled = util.Resolvable[context.FieldContext[M], bool]{StaticValue: value, IsStatic: true}
}

func (i *ResolvableInput[M, Context]) SetLive(live any) *ResolvableInput[M, Context] {
	util.SetFieldValue(&i.BaseResolvableFormField.Live, live)
	return i
}

func (i *ResolvableInput[M, Context]) SetDebounce(debounce any) *ResolvableInput[M, Context] {
	util.SetFieldValue(&i.BaseResolvableFormField.Debounce, debounce)
	return i
}

func (i *ResolvableInput[M, Context]) Copy() field.ResolvableFormField[context.FieldContext[M]] {
	return &ResolvableInput[M, context.FieldContext[M]]{
		BaseResolvableFormField: i.BaseResolvableFormField.Copy(),
		Text_:                   i.Text_,
		Action_:                 i.Action_,
		Description_:            i.Description_,
		Inline:                  i.Inline,
		SuffixIcon:              i.SuffixIcon,
		PrefixIcon:              i.PrefixIcon,
	}
}
