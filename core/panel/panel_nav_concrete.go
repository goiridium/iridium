package panel

import "github.com/iridiumgo/iridium/core/layout/navigation"

func (a *PanelConcrete) CreateNavBar() *navigation.NavBar {
	panelPrefix := a.path

	var navigationElements []navigation.INavigationGroup
	for _, pg := range a.pages {
		navigationElements = append(navigationElements, pg)
	}
	for _, resource := range a.resources {
		navigationElements = append(navigationElements, resource)
	}

	return navigation.NewNavBar(panelPrefix, navigationElements, a.UserMenuObj, a.HeaderActionsArr, a.HeaderTemplComponents, a.NavTopMenu)
}
