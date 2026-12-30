package tabs

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium-icons/icon"
	"github.com/goiridium/iridium/core/attributes/shortcuts"

	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/internal/viewname"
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
	return registry.MustResolveTypedView(viewname.Tab, t)
}
