package blocks

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium-icons/icon"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/blocks/config"
	"github.com/iridiumgo/iridium/core/util"
)

type ButtonConcrete struct {
	NameStr      string
	LabelStr     string
	StyleStr     config.ButtonStyle
	SizeStr      config.ButtonSize
	DisabledBool bool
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

func (b *ButtonConcrete) GetName() string {
	return b.NameStr
}

func (b *ButtonConcrete) GetLabel() string {
	return b.LabelStr
}

func (b *ButtonConcrete) GetSize() config.ButtonSize {
	return b.SizeStr
}

func (b *ButtonConcrete) GetStyle() config.ButtonStyle {
	return b.StyleStr
}

func (b *ButtonConcrete) GetIcon() *icon.Icon {
	return b.IconObj
}

func (b *ButtonConcrete) IsDisabled() bool {
	return b.DisabledBool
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

func (b *ButtonConcrete) SetAttributes(attributes map[string]any) *ButtonConcrete {
	b.AttributeMap = attributes
	return b
}

func (b *ButtonConcrete) GetAttributes() templ.Attributes {
	return b.AttributeMap
}

func (b *ButtonConcrete) Component() templ.Component {
	return util.UnwrapComponent(bootstrap.ResolveTypedView(views.Button, b))
}
