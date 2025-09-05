package panel

import "github.com/asosick/iridium/core/layout/navigation"

func (a *Panel) CreateNavBar() *navigation.NavBar {
	panelPrefix := a.GetPath()

	var navigationElements []navigation.INavigationGroup
	for _, pg := range a.GetPages() {
		navigationElements = append(navigationElements, pg)
	}
	for _, resource := range a.GetResources() {
		navigationElements = append(navigationElements, resource)
	}

	return navigation.NewNavBar(panelPrefix, navigationElements)
}
