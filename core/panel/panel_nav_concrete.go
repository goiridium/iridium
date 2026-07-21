package panel

import (
	"github.com/iridiumgo/iridium/core/layout/navigation"
	"github.com/iridiumgo/iridium/core/page/panel/IPanel"
)

func (a *PanelConcrete) CreateNavBar() *navigation.NavBar {
	panelPrefix := a.path

	navigationElements := make([]IPanel.IPanelNavElement, 0, len(a.items))
	for _, item := range a.items {
		navigationElements = append(navigationElements, item)
	}

	return navigation.NewNavBar(panelPrefix, navigationElements, a.UserMenuObj, a.HeaderActionsArr, a.HeaderTemplComponents, a.PersistedNotificationTrigger, a.NavTopMenu, a.navGroupOrder)
}
