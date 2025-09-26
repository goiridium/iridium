package panel_registry

import (
	"github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/core/panel"
)

var Registry = &BaseRegistry{
	panels: make([]*panel.Panel, 0),
}

type BaseRegistry struct {
	panels        []*panel.Panel
	externalPages []page.IExternalPage
}

func (br *BaseRegistry) RegisterPanels(panel ...*panel.Panel) *BaseRegistry {
	br.panels = panel
	return br
}

func (br *BaseRegistry) GetPanels() []*panel.Panel {
	return br.panels
}

func (br *BaseRegistry) GetPanel(id string) (*panel.Panel, bool) {
	for _, p := range br.panels {
		if id == p.GetID() {
			return p, true
		}
	}
	return nil, false
}

func (br *BaseRegistry) RegisterExternalPages(pages ...page.IExternalPage) *BaseRegistry {
	br.externalPages = pages
	return br
}

func (br *BaseRegistry) GetExternalPages() []page.IExternalPage {
	return br.externalPages
}
