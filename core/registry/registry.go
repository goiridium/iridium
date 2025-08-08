package registry

import (
	"github.com/asosick/iridium/core/panel"
)

var Registry = &BaseRegistry{
	panels: make([]*panel.Panel, 0),
}

type BaseRegistry struct {
	panels []*panel.Panel
}

func (br *BaseRegistry) RegisterPanels(panel ...*panel.Panel) *BaseRegistry {
	br.panels = panel
	return br
}

func (br *BaseRegistry) GetPanels() []*panel.Panel {
	return br.panels
}

func (br *BaseRegistry) GetPanel(name string) (*panel.Panel, bool) {
	for _, p := range br.panels {
		if name == p.GetID() {
			return p, true
		}
	}
	return nil, false
}
