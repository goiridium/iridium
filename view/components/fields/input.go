package fields

import (
	"github.com/a-h/templ"
	"iridium/core"
	"iridium/core/context"
	"iridium/core/util"
)

type ResolvedInput struct {
	core.BaseField
	text        string
	action      func()
	description string
	Inline      bool
	SuffixIcon  string
	PrefixIcon  string
}

type ResolvableInput[Context any] struct {
	core.BaseResolvableField[Context]
	text        util.Resolvable[Context, string]
	action      util.Resolvable[Context, func()]
	description util.Resolvable[Context, string]
	Inline      util.Resolvable[Context, bool]
	SuffixIcon  util.Resolvable[Context, string]
	PrefixIcon  util.Resolvable[Context, string]
}

// Change this to return a pointer
func NewFormInput[M any](name string) *ResolvableInput[context.FieldContext[M]] {
	return &ResolvableInput[context.FieldContext[M]]{
		BaseResolvableField: core.BaseResolvableField[context.FieldContext[M]]{
			Name: name,
		},
	}
}

func NewTableInput[M any](name string) *ResolvableInput[context.TableFieldContext[M]] {
	return &ResolvableInput[context.TableFieldContext[M]]{
		BaseResolvableField: core.BaseResolvableField[context.TableFieldContext[M]]{
			Name: name,
		},
	}
}

func (i *ResolvableInput[Context]) Resolve(context *Context) ResolvedInput {
	return ResolvedInput{
		BaseField:   i.BaseResolvableField.Resolve(context),
		text:        i.text.Get(context),
		action:      i.action.Get(context),
		description: i.description.Get(context),
		Inline:      i.Inline.Get(context),
		SuffixIcon:  i.SuffixIcon.Get(context),
		PrefixIcon:  i.PrefixIcon.Get(context),
	}
}

func (i *ResolvableInput[Context]) Component(context *Context) templ.Component {
	resolved := i.Resolve(context)
	return resolved.Component()
}

func (i *ResolvableInput[Context]) SetLabel(label any) *ResolvableInput[Context] {
	util.SetFieldValue(&i.Label, label)
	return i
}

func (i *ResolvableInput[Context]) SetDefaultValue(value any) *ResolvableInput[Context] {
	util.SetFieldValue(&i.DefaultValue, value)
	return i
}

// Resolved

func (i *ResolvedInput) SetLabel(label string) *ResolvedInput {
	i.Label = label
	return i
}

func NewResolvedInput(name string) *ResolvedInput {
	return &ResolvedInput{
		BaseField: core.BaseField{
			Name: name,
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
	i.BaseField.ColumnSpan(spans)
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
	i.BaseField.Attributes = attributes
	return i
}

func (i *ResolvableInput[Context]) ISetDefaultValue(value string) {
	i.DefaultValue = util.Resolvable[Context, string]{StaticValue: value, IsStatic: true}
}

func (i *ResolvableInput[Context]) ISetDisabled(value bool) {
	i.Disabled = util.Resolvable[Context, bool]{StaticValue: value, IsStatic: true}
}
