package fields

import (
	"github.com/a-h/templ"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/field"
	"github.com/asosick/iridium/core/rules"
	"github.com/asosick/iridium/core/util"
)

type ResolvedInput struct {
	field.BaseConcreteFormField
	text        string
	action      func()
	description string
	Inline      bool
	SuffixIcon  string
	PrefixIcon  string
}

type ResolvableInput[M any, Context context.FieldContext[M]] struct {
	field.BaseResolvableFormField[M, context.FieldContext[M]]
	text        util.Resolvable[context.FieldContext[M], string]
	action      util.Resolvable[context.FieldContext[M], func()]
	description util.Resolvable[context.FieldContext[M], string]
	Inline      util.Resolvable[context.FieldContext[M], bool]
	SuffixIcon  util.Resolvable[context.FieldContext[M], string]
	PrefixIcon  util.Resolvable[context.FieldContext[M], string]
}

// Change this to return a pointer
func NewFormInput[M any](name string) *ResolvableInput[M, context.FieldContext[M]] {
	return &ResolvableInput[M, context.FieldContext[M]]{
		BaseResolvableFormField: field.BaseResolvableFormField[M, context.FieldContext[M]]{
			BaseResolvableField: field.BaseResolvableField[M, context.FieldContext[M]]{
				Name:  name,
				Label: util.Resolvable[context.FieldContext[M], string]{StaticValue: name, IsStatic: true},
			},
		},
	}
}

//
//func NewTableInput[M any](name string) *ResolvableInput[M, context.TableFieldContext[M]] {
//	return &ResolvableInput[M, context.TableFieldContext[M]]{
//		BaseResolvableField: core.BaseResolvableField[M, context.TableFieldContext[M]]{
//			Name: name,
//		},
//	}
//}

func (i *ResolvableInput[M, Context]) Resolve(context *context.FieldContext[M], withValidation bool) field.Field {
	return &ResolvedInput{
		BaseConcreteFormField: i.BaseResolvableFormField.Resolve(context, withValidation),
		text:                  i.text.Get(context),
		action:                i.action.Get(context),
		description:           i.description.Get(context),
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

// Resolved

func (i *ResolvedInput) SetLabel(label string) *ResolvedInput {
	i.Label = label
	return i
}

func NewResolvedInput(name string) *ResolvedInput {
	return &ResolvedInput{
		BaseConcreteFormField: field.BaseConcreteFormField{
			BaseConcreteField: field.BaseConcreteField{
				Name: name,
			},
		},
	}
}

func (i *ResolvedInput) Text(t string) *ResolvedInput {
	i.text = t
	return i
}

func (i *ResolvedInput) Action(action func()) *ResolvedInput {
	i.action = action
	return i
}

func (i *ResolvedInput) Description(description string) *ResolvedInput {
	i.description = description
	return i
}

// Override
func (i *ResolvedInput) ColumnSpan(spans interface{}) *ResolvedInput {
	i.BaseConcreteField.ColumnSpan(spans)
	return i
}

func (i *ResolvedInput) SetInline(inline bool) *ResolvedInput {
	i.Inline = inline
	return i
}

func (i *ResolvedInput) IsInline() bool {
	return i.Inline
}

func (i *ResolvedInput) SetSuffixIcon(icon string) *ResolvedInput {
	i.SuffixIcon = icon
	return i
}

func (i *ResolvedInput) SetPrefixIcon(icon string) *ResolvedInput {
	i.PrefixIcon = icon
	return i
}

func (i *ResolvedInput) SetAttributes(attributes map[string]any) *ResolvedInput {
	i.BaseConcreteField.Attributes = attributes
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
