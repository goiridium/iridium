package components

import (
	"github.com/a-h/templ"
	"github.com/asosick/iridium-icons/icon"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/views"
	"github.com/asosick/iridium/core/field"
	"github.com/asosick/iridium/core/util"

	"strings"
)

type Button struct {
	field.BaseConcreteField
	Style ButtonStyle
	Size  ButtonSize
	Icon  *icon.Icon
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
			NameStr:  name,
			LabelStr: name,
		},
		Style: ButtonStylePrimary,
		Size:  ButtonSizeSmall,
	}
}

func (b *Button) SetLabel(m string) *Button {
	b.LabelStr = m
	return b
}

func (b *Button) SetIcon(i *icon.Icon) *Button {
	b.Icon = i
	return b
}

func (b *Button) SetStyle(s ButtonStyle) *Button {
	b.Style = s
	return b
}

func (b *Button) IconButton() *Button {
	b.LabelStr = ""
	return b
}

func (b *Button) SetSize(size ButtonSize) *Button {
	b.Size = size
	return b
}

func (b *Button) SetValue(value string) *Button {
	b.ValueArr = []string{value}
	return b
}

func (b *Button) GetCSSStyle() string {
	sb := strings.Builder{}
	sb.WriteString("btn")
	if b.Size != "" {
		sb.WriteString("-" + b.Size.String())
	}
	if b.Style != ButtonStylePrimary {
		sb.WriteString("-" + b.Style.String())
	}
	return sb.String()
}

// Override
func (b *Button) ColumnSpan(spans interface{}) *Button {
	b.BaseConcreteField.ColumnSpan(spans)
	return b
}

func (b *Button) SetAttributes(attributes map[string]any) *Button {
	b.BaseConcreteField.AttributesMap = attributes
	return b
}

func (b *Button) Component() templ.Component {
	return util.UnwrapComponent(bootstrap.ResolveTypedView[Button](views.Button, b))
}
