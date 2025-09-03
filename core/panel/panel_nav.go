package panel

import "github.com/asosick/iridium/core/layout/navigation"

func (a *Panel) CreateNavBar() *navigation.NavBar {
	panelPrefix := a.GetPath()

	var navigationElements []navigation.NavigationElement
	for _, pg := range a.GetPages() {
		navigationElements = append(navigationElements, pg)
	}
	for _, resource := range a.GetResources() {
		for _, pg := range resource.GetPages() {
			navigationElements = append(navigationElements, pg)
		}
	}

	return navigation.NewNavBar(panelPrefix, navigationElements)
}
