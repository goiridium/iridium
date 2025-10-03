package tabs

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium-icons/icon"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/field"
)

type TabConcrete struct {
	KeyStr         string
	TitleStr       string
	SchemaArr      []field.IFormField
	AttributesMap  templ.Attributes
	PrefixIconObj  *icon.Icon
	PostfixIconObj *icon.Icon
	PrefixTextStr  string
	PostfixTextStr string
	DisabledBool   bool
}

func NewTabConcrete() *TabConcrete {
	return &TabConcrete{}
}

// Other

// Component converts the tab to it's templ.Component representation
func (t *TabConcrete) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.Tab, t)
}
