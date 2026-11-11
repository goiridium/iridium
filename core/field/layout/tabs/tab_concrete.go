package tabs

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/attributes/shortcuts"
	"github.com/iridiumgo/iridium-icons/icon"

	"github.com/goiridium/iridium/bootstrap"
	"github.com/goiridium/iridium/bootstrap/views"
	"github.com/goiridium/iridium/core/field"
)

type TabConcrete struct {
	*field.BaseFormFieldLayoutConcrete
	PrefixIconObj  *icon.Icon
	PostfixIconObj *icon.Icon
	PrefixTextStr  string
	PostfixTextStr string
	ShortcutObj    *shortcuts.Shortcut
}

func NewTabConcrete() *TabConcrete {
	return &TabConcrete{}
}

// Other

// Component converts the tab to it's templ.Component representation
func (t *TabConcrete) Component() templ.Component {
	if t.HiddenBool {
		return templ.NopComponent
	}
	return bootstrap.MustResolveTypedView(views.Tab, t)
}
