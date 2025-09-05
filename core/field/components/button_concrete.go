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

type ButtonConcrete struct {
	field.BaseFieldConcrete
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

func NewButton(name string) *ButtonConcrete {
	return &ButtonConcrete{
		BaseFieldConcrete: field.BaseFieldConcrete{
			NameStr:  name,
			LabelStr: name,
		},
		Style: ButtonStylePrimary,
		Size:  ButtonSizeSmall,
	}
}

func (b *ButtonConcrete) SetLabel(m string) *ButtonConcrete {
	b.LabelStr = m
	return b
}

func (b *ButtonConcrete) SetIcon(i *icon.Icon) *ButtonConcrete {
	b.Icon = i
	return b
}

func (b *ButtonConcrete) SetStyle(s ButtonStyle) *ButtonConcrete {
	b.Style = s
	return b
}

func (b *ButtonConcrete) IconButton() *ButtonConcrete {
	b.LabelStr = ""
	return b
}

func (b *ButtonConcrete) SetSize(size ButtonSize) *ButtonConcrete {
	b.Size = size
	return b
}

func (b *ButtonConcrete) SetValue(value string) *ButtonConcrete {
	b.ValueArr = []string{value}
	return b
}

func (b *ButtonConcrete) GetCSSStyle() string {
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
func (b *ButtonConcrete) ColumnSpan(spans interface{}) *ButtonConcrete {
	b.BaseFieldConcrete.ColumnSpan(spans)
	return b
}

func (b *ButtonConcrete) SetAttributes(attributes map[string]any) *ButtonConcrete {
	b.BaseFieldConcrete.AttributesMap = attributes
	return b
}

func (b *ButtonConcrete) Component() templ.Component {
	return util.UnwrapComponent(bootstrap.ResolveTypedView[ButtonConcrete](views.Button, b))
}
