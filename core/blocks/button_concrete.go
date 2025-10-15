package blocks

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium-icons/icon"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/blocks/config"
	"github.com/iridiumgo/iridium/core/util"

	"strings"
)

type ButtonConcrete struct {
	LabelStr     string
	StyleStr     config.ButtonStyle
	SizeStr      config.ButtonSize
	IconObj      *icon.Icon
	AttributeMap templ.Attributes
}

func NewButton(name string) *ButtonConcrete {
	return &ButtonConcrete{
		LabelStr: name,
		StyleStr: config.ButtonStylePrimary,
		SizeStr:  config.ButtonSizeSmall,
	}
}

func (b *ButtonConcrete) SetLabel(m string) *ButtonConcrete {
	b.LabelStr = m
	return b
}

func (b *ButtonConcrete) SetIcon(i *icon.Icon) *ButtonConcrete {
	b.IconObj = i
	return b
}

func (b *ButtonConcrete) SetStyle(s config.ButtonStyle) *ButtonConcrete {
	b.StyleStr = s
	return b
}

func (b *ButtonConcrete) IconButton() *ButtonConcrete {
	b.LabelStr = ""
	return b
}

func (b *ButtonConcrete) SetSize(size config.ButtonSize) *ButtonConcrete {
	b.SizeStr = size
	return b
}

func (b *ButtonConcrete) GetCSSStyle() string {
	sb := strings.Builder{}
	sb.WriteString("btn")
	if b.SizeStr != "" {
		sb.WriteString("-" + b.SizeStr.String())
	}
	if b.StyleStr != config.ButtonStylePrimary {
		sb.WriteString("-" + b.StyleStr.String())
	}
	return sb.String()
}

func (b *ButtonConcrete) SetAttributes(attributes map[string]any) *ButtonConcrete {
	b.AttributeMap = attributes
	return b
}

func (b *ButtonConcrete) Component() templ.Component {
	return util.UnwrapComponent(bootstrap.ResolveTypedView(views.Button, b))
}
