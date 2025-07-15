package fields

import "iridium/core"

type Input struct {
	core.BaseField
	text        string
	action      func()
	description string
	Inline      bool
	SuffixIcon  string
	PrefixIcon  string
}

func (i *Input) SetLabel(label string) *Input {
	i.Label = label
	return i
}

func NewInput(field string) *Input {
	return &Input{
		BaseField: core.BaseField{
			Name:        field,
			StructField: field,
		},
		//text: field,
	}
}

func (i *Input) Text(t string) *Input {
	i.text = t
	return i
}

func (i *Input) Action(action func()) *Input {
	i.action = action
	return i
}

func (i *Input) Description(description string) *Input {
	i.description = description
	return i
}

// Override
func (i *Input) ColumnSpan(spans interface{}) *Input {
	i.BaseField.ColumnSpan(spans)
	return i
}

func (i *Input) SetInline(inline bool) *Input {
	i.Inline = inline
	return i
}

func (i *Input) IsInline() bool {
	return i.Inline
}

func (i *Input) SetSuffixIcon(icon string) *Input {
	i.SuffixIcon = icon
	return i
}

func (i *Input) SetPrefixIcon(icon string) *Input {
	i.PrefixIcon = icon
	return i
}

func (i *Input) SetAttributes(attributes map[string]any) *Input {
	i.BaseField.Attributes = attributes
	return i
}
