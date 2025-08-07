package fields

import (
	"github.com/asosick/iridium/core/field"
	"strings"
)

type Button struct {
	field.BaseConcreteField
	style ButtonStyle
	size  ButtonSize
	icon  string
}

type ButtonStyle string

const (
	ButtonStylePrimary     ButtonStyle = ""
	ButtonStyleSecondary   ButtonStyle = "secondary"
	ButtonStyleDestructive ButtonStyle = "destructive"
	ButtonStyleOutline     ButtonStyle = "outline"
	ButtonStyleGhost       ButtonStyle = "ghost"
)

func (style ButtonStyle) String() string {
	return string(style)
}

type ButtonSize string

const (
	ButtonSizeSmall ButtonSize = "sm"
	ButtonSizeLarge ButtonSize = "lg"
)

func (size ButtonSize) String() string {
	return string(size)
}

func NewButton(name string) *Button {
	return &Button{
		BaseConcreteField: field.BaseConcreteField{
			Name:  name,
			Label: name,
		},
		style: ButtonStylePrimary,
		size:  ButtonSizeSmall,
	}
}

func (b *Button) SetLabel(m string) *Button {
	b.Label = m
	return b
}

func (b *Button) SetIcon(i string) *Button {
	b.icon = i
	return b
}

func (b *Button) SetStyle(s ButtonStyle) *Button {
	b.style = s
	return b
}

func (b *Button) IconButton() *Button {
	b.Label = ""
	return b
}

func (b *Button) SetSize(size ButtonSize) *Button {
	b.size = size
	return b
}

func (b *Button) SetValue(value string) *Button {
	b.Value = []string{value}
	return b
}

func (b *Button) GetCSSStyle() string {
	sb := strings.Builder{}
	sb.WriteString("btn")
	sb.WriteString("-" + b.size.String())
	if b.style != ButtonStylePrimary {
		sb.WriteString("-" + b.style.String())
	}
	return sb.String()
}

// Override
func (b *Button) ColumnSpan(spans interface{}) *Button {
	b.BaseConcreteField.ColumnSpan(spans)
	return b
}

func (b *Button) SetAttributes(attributes map[string]any) *Button {
	b.BaseConcreteField.Attributes = attributes
	return b
}
