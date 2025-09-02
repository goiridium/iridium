package panel

import "github.com/asosick/iridium/core/layout/navigation"

func (a *Panel) CreateNavBar() *navigation.NavBar {
	navBar := navigation.NavBar{
		URLPrefix: a.path,
		Links:     nil,
	}

	navGroups := make([]navigation.NavLinkGroup, 0)

	// Pages
	for _, page := range a.GetPages() {
		subLinks := make([]navigation.NavLink, 0)

		navGroups = append(
			navGroups, navigation.NavLinkGroup{
				Group: "group1",
				Order: 1,
				Link: navigation.NavLink{
					Order: 1,
					Label: page.GetName(),
					URL:   page.GetSlug(),
					Icon:  page.GetIcon(),
				},
				SubLinks: subLinks,
			},
		)
	}

	// Resources
	for _, page := range a.GetResources() {
		subLinks := make([]navigation.NavLink, 0)

		navGroups = append(
			navGroups, navigation.NavLinkGroup{
				Group: "group1",
				Order: 1,
				Link: navigation.NavLink{
					Order: 1,
					Label: page.GetName(),
				},
				SubLinks: subLinks,
			},
		)
	}
	navBar.Links = navGroups
	return &navBar
}
