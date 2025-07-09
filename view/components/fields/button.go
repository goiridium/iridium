package fields

import "iridium/core"

type Button struct {
	core.BaseField
	message string
	color   string
	mode    string
	icon    string
}

func NewButton() *Button {
	return &Button{}
}

func (b *Button) Message(m string) *Button {
	b.message = m
	return b
}

func (b *Button) Icon(i string) *Button {
	b.icon = i
	return b
}

func (b *Button) Mode(m string) *Button {
	b.mode = m
	return b
}

func (b *Button) Colour(c string) *Button {
	b.color = c
	return b
}

// Override
func (b *Button) ColumnSpan(spans interface{}) *Button {
	b.BaseField.ColumnSpan(spans)
	return b
}
