package components

import (
	"github.com/a-h/templ"

	"github.com/asosick/iridium-icons/icon"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/views"
	"github.com/asosick/iridium/core/field"
	"github.com/asosick/iridium/core/logger"
	"github.com/asosick/iridium/core/util"
)

type ConcreteInput struct {
	field.BaseConcreteFormField
	TextStr        string
	ActionFn       func()
	DescriptionStr string
	InlineBool     bool
	SuffixIconObj  *icon.Icon
	PrefixIconObj  *icon.Icon
}

func NewConcreteInput(name string) *ConcreteInput {
	return &ConcreteInput{
		BaseConcreteFormField: *field.NewBaseConcreteFormField(name),
		ActionFn: func() {
			logger.Assert("ActionFN not implemented for ConcreteInput. This is a bug. Please report it.")
		},
	}
}

func (i *ConcreteInput) Text(t string) *ConcreteInput {
	i.TextStr = t
	return i
}

func (i *ConcreteInput) Action(action func()) *ConcreteInput {
	i.ActionFn = action
	return i
}

func (i *ConcreteInput) Description(description string) *ConcreteInput {
	i.DescriptionStr = description
	return i
}

// Override
func (i *ConcreteInput) ColumnSpan(spans interface{}) *ConcreteInput {
	i.BaseConcreteField.ColumnSpan(spans)
	return i
}

func (i *ConcreteInput) SetInline(inline bool) *ConcreteInput {
	i.InlineBool = inline
	return i
}

func (i *ConcreteInput) IsInline() bool {
	return i.InlineBool
}

// Setters

func (i *ConcreteInput) SetSuffixIcon(icon *icon.Icon) *ConcreteInput {
	i.SuffixIconObj = icon
	return i
}

func (i *ConcreteInput) SetPrefixIcon(icon *icon.Icon) *ConcreteInput {
	i.PrefixIconObj = icon
	return i
}

func (i *ConcreteInput) SetAttributes(attributes map[string]any) *ConcreteInput {
	i.BaseConcreteField.AttributesMap = attributes
	return i
}

func (i *ConcreteInput) SetLabel(label string) *ConcreteInput {
	i.LabelStr = label
	return i
}

func (i *ConcreteInput) GetDebounceRate() string {
	return i.BaseConcreteFormField.CDebounce
}

func (i *ConcreteInput) Component() templ.Component {
	return util.UnwrapComponent(bootstrap.ResolveTypedView[ConcreteInput](views.Input, i))
}
