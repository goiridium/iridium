package menu

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/attributes/shortcuts"
)

type MenuActionConcrete struct {
	NameStr         string
	LabelStr        string
	IconObj         *icon.Icon
	ShortCutObj     *shortcuts.Shortcut
	DisabledBool    bool
	AttributesMap   templ.Attributes
	TopSeparator    bool
	BottomSeparator bool
}

// View Interface

func (mac *MenuActionConcrete) GetName() string {
	return mac.NameStr
}

func (mac *MenuActionConcrete) GetLabel() string {
	return mac.LabelStr
}

func (mac *MenuActionConcrete) GetAttributes() templ.Attributes {
	return mac.AttributesMap
}

func (mac *MenuActionConcrete) GetIcon() *icon.Icon {
	return mac.IconObj
}

func (mac *MenuActionConcrete) IsDisabled() bool {
	return mac.DisabledBool
}

func (mac *MenuActionConcrete) GetShortcut() *shortcuts.Shortcut {
	return mac.ShortCutObj
}

func (mac *MenuActionConcrete) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.MenuAction, mac)
}
