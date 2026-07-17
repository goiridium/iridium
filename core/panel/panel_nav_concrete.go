package panel

import (
	"github.com/iridiumgo/iridium/core/layout/navigation"
	"github.com/iridiumgo/iridium/core/page/panel/IPanel"
)

func (a *PanelConcrete) CreateNavBar() *navigation.NavBar {
	panelPrefix := a.path

	var navigationElements []IPanel.IPanelNavElement
	for _, pg := range a.pages {
		navigationElements = append(navigationElements, pg)
	}
	for _, group := range a.navGroups {
		navigationElements = append(navigationElements, group)
	}
	for _, resource := range a.resources {
		navigationElements = append(navigationElements, resource)
	}

	return navigation.NewNavBar(panelPrefix, navigationElements, a.UserMenuObj, a.HeaderActionsArr, a.HeaderTemplComponents, a.NavTopMenu, a.navGroupOrder)
}
