package tabs

import (
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
)

type TabConcrete struct {
}

func NewTabConcrete() *TabConcrete {
	return &TabConcrete{}
}

// Other

// Component converts the tab to it's templ.Component representation
func (t *TabConcrete) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.Tab, t)
}
