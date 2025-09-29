package components

import (
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium-icons/icon"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/util"
)

type InputConcrete struct {
	field.BaseFormFieldConcrete
	TypeStr          string
	ModeStr          string
	NumericStepInt   int
	AutoCompleteBool bool
	TextStr          string
	ActionFn         func()
	DescriptionStr   string
	InlineBool       bool
	PostfixIconObj   *icon.Icon
	PrefixIconObj    *icon.Icon
}

func (i *InputConcrete) ResolveView() templ.Component {
	return util.UnwrapComponent(bootstrap.ResolveTypedView(views.Input, i))
}

func NewInputConcrete(name string) *InputConcrete {
	return &InputConcrete{
		BaseFormFieldConcrete: *field.NewBaseFormFieldConcrete(name),
		ActionFn: func() {
			logger.Assert("ActionFN not implemented for InputConcrete. This is a bug. Please report it.")
		},
	}
}

func (i *InputConcrete) Text(t string) *InputConcrete {
	i.TextStr = t
	return i
}

func (i *InputConcrete) Action(action func()) *InputConcrete {
	i.ActionFn = action
	return i
}

func (i *InputConcrete) Description(description string) *InputConcrete {
	i.DescriptionStr = description
	return i
}

// Override
func (i *InputConcrete) ColumnSpan(spans interface{}) *InputConcrete {
	i.BaseFieldConcrete.ColumnSpan(spans)
	return i
}

func (i *InputConcrete) SetInline(inline bool) *InputConcrete {
	i.InlineBool = inline
	return i
}

func (i *InputConcrete) IsInline() bool {
	return i.InlineBool
}

// Setters

func (i *InputConcrete) SetSuffixIcon(icon *icon.Icon) *InputConcrete {
	i.PostfixIconObj = icon
	return i
}

func (i *InputConcrete) SetPrefixIcon(icon *icon.Icon) *InputConcrete {
	i.PrefixIconObj = icon
	return i
}

func (i *InputConcrete) SetAttributes(attributes map[string]any) *InputConcrete {
	i.BaseFieldConcrete.AttributesMap = attributes
	return i
}

func (i *InputConcrete) SetLabel(label string) *InputConcrete {
	i.LabelStr = label
	return i
}

func (i *InputConcrete) GetDebounceRate() string {
	return i.BaseFormFieldConcrete.CDebounce
}

func (i *InputConcrete) Component() templ.Component {
	return util.UnwrapComponent(bootstrap.ResolveTypedView(views.Input, i))
}
