package fields

import (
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

type ResolvableInput struct {
	core.BaseResolvableField
	text        util.Resolvable[string]
	action      util.Resolvable[func()]
	description util.Resolvable[string]
	Inline      util.Resolvable[bool]
	SuffixIcon  util.Resolvable[string]
	PrefixIcon  util.Resolvable[string]
}

func NewInput(name string) *ResolvableInput {
	return &ResolvableInput{
		BaseResolvableField: core.BaseResolvableField{
			Name: util.Resolvable[string]{StaticValue: name, IsStatic: true},
		},
	}
}

func (i *ResolvableInput[Context]) Resolve(context *Context) *ResolvedInput {
	return &ResolvedInput{
		BaseField:   i.BaseResolvableField.Resolve(context),
		text:        i.text.Get(context),
		action:      i.action.Get(context),
		description: i.description.Get(context),
		Inline:      i.Inline.Get(context),
		SuffixIcon:  i.SuffixIcon.Get(context),
		PrefixIcon:  i.PrefixIcon.Get(context),
	}
}

func (i *ResolvableInput[Context]) SetLabel(label any) *ResolvableInput[Context] {
	util.SetFieldValue(&i.Label, label)
	return i
}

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
