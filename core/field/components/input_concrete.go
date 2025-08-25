package components

import (
	"github.com/a-h/templ"
	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/core/field"
	"github.com/asosick/iridium/core/util"
)

type ConcreteInput struct {
	field.BaseConcreteFormField
	Text_        string
	Action_      func()
	Description_ string
	Inline       bool
	SuffixIcon   string
	PrefixIcon   string
}

func NewConcreteInput(name string) *ConcreteInput {
	return &ConcreteInput{
		BaseConcreteFormField: field.BaseConcreteFormField{
			BaseConcreteField: field.BaseConcreteField{
				Name: name,
			},
		},
	}
}

func (i *ConcreteInput) Text(t string) *ConcreteInput {
	i.Text_ = t
	return i
}

func (i *ConcreteInput) Action(action func()) *ConcreteInput {
	i.Action_ = action
	return i
}

func (i *ConcreteInput) Description(description string) *ConcreteInput {
	i.Description_ = description
	return i
}

// Override
func (i *ConcreteInput) ColumnSpan(spans interface{}) *ConcreteInput {
	i.BaseConcreteField.ColumnSpan(spans)
	return i
}

func (i *ConcreteInput) SetInline(inline bool) *ConcreteInput {
	i.Inline = inline
	return i
}

func (i *ConcreteInput) IsInline() bool {
	return i.Inline
}

// Setters

func (i *ConcreteInput) SetSuffixIcon(icon string) *ConcreteInput {
	i.SuffixIcon = icon
	return i
}

func (i *ConcreteInput) SetPrefixIcon(icon string) *ConcreteInput {
	i.PrefixIcon = icon
	return i
}

func (i *ConcreteInput) SetAttributes(attributes map[string]any) *ConcreteInput {
	i.BaseConcreteField.Attributes = attributes
	return i
}

func (i *ConcreteInput) SetLabel(label string) *ConcreteInput {
	i.Label = label
	return i
}

func (i *ConcreteInput) GetDebounceRate() string {
	return i.BaseConcreteFormField.Debounce
}

func (i *ConcreteInput) Component() templ.Component {
	return util.UnwrapComponent(bootstrap.ResolveTypedView[ConcreteInput](bootstrap.Input, i))
}
