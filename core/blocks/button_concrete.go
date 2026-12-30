package blocks

import (
	"maps"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium-icons/icon"
	"github.com/goiridium/iridium/core/attributes/shortcuts"

	"github.com/goiridium/iridium/core/blocks/config"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/internal/viewname"
)

type ButtonConcrete struct {
	NameStr                    string
	LabelStr                   string
	TooltipStr                 string
	StyleStr                   config.ButtonStyle
	SizeStr                    config.ButtonSize
	DisabledBool               bool
	HiddenBool                 bool
	IconObj                    *icon.Icon
	ShortcutObj                *shortcuts.Shortcut
	HideShortcutBool           bool
	RequiresConfirmationBool   bool
	ConfirmationMessageStr     string
	ConfirmationTitleStr       string
	ConfirmationButtonLabelStr string
	IsHTMLLinkBool             bool
	AttributesMap              templ.Attributes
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

func (b *ButtonConcrete) GetTooltip() string {
	return b.TooltipStr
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

func (b *ButtonConcrete) IsHidden() bool {
	return b.HiddenBool
}

func (b *ButtonConcrete) IsHTMLLink() bool { return b.IsHTMLLinkBool }

func (b *ButtonConcrete) IsShortcutHidden() bool {
	return b.HideShortcutBool
}

func (b *ButtonConcrete) GetShortcut() *shortcuts.Shortcut {
	return b.ShortcutObj
}

func (b *ButtonConcrete) SetLabel(m string) *ButtonConcrete {
	b.LabelStr = m
	return b
}

func (b *ButtonConcrete) SetIcon(i *icon.Icon) *ButtonConcrete {
	b.IconObj = i
	return b
}

func (b *ButtonConcrete) SetTooltip(tooltip string) *ButtonConcrete {
	b.TooltipStr = tooltip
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

// Attributes sets extra HTML attributes on the button.
func (b *ButtonConcrete) Attributes(attributes templ.Attributes) *ButtonConcrete {
	b.AttributesMap = attributes
	return b
}

func (b *ButtonConcrete) GetAttributes() templ.Attributes {
	return b.AttributesMap
}

func (b *ButtonConcrete) Component() templ.Component {
	return registry.MustResolveTypedView(viewname.Button, b)
}

func (br *ButtonConcrete) Copy() *ButtonConcrete {
	// Deep copy the attributes map
	copiedAttrs := make(map[string]any)
	if br.AttributesMap != nil {
		maps.Copy(copiedAttrs, br.AttributesMap)
	}

	return &ButtonConcrete{
		NameStr:                    br.NameStr,
		LabelStr:                   br.LabelStr,
		TooltipStr:                 br.TooltipStr,
		IconObj:                    br.IconObj,
		StyleStr:                   br.StyleStr,
		SizeStr:                    br.SizeStr,
		DisabledBool:               br.DisabledBool,
		HiddenBool:                 br.HiddenBool,
		ShortcutObj:                br.ShortcutObj,
		HideShortcutBool:           br.HideShortcutBool,
		RequiresConfirmationBool:   br.RequiresConfirmationBool,
		ConfirmationMessageStr:     br.ConfirmationMessageStr,
		ConfirmationTitleStr:       br.ConfirmationTitleStr,
		ConfirmationButtonLabelStr: br.ConfirmationButtonLabelStr,
		IsHTMLLinkBool:             br.IsHTMLLinkBool,
		AttributesMap:              copiedAttrs,
	}
}
