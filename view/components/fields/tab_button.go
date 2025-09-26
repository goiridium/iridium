package fields

import "github.com/iridiumgo/iridium/core/field"

type TabButton struct {
	field.BaseFieldConcrete
	Options map[string]string
}

func NewTabButton(name string) *TabButton {
	return &TabButton{
		BaseFieldConcrete: field.BaseFieldConcrete{
			NameStr: name,
		},
	}
}

func (tb *TabButton) SetOptions(options map[string]string) *TabButton {
	tb.Options = options
	return tb
}

func (tb *TabButton) SetLabel(label string) *TabButton {
	tb.LabelStr = label
	return tb
}

func (tb *TabButton) SetName(name string) *TabButton {
	tb.NameStr = name
	return tb
}

func (tb *TabButton) SetAttributes(attributes map[string]any) *TabButton {
	tb.BaseFieldConcrete.AttributesMap = attributes
	return tb
}
