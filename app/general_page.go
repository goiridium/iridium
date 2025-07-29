package app

import "iridium/core/page"

func GeneralPage() page.Page {
	p := page.ComponentPage{
		BasePage: page.BasePage{
			Name: "General Page",
			Slug: "/admin/general-page",
		},
	}
	p.SetComponent(GeneralPageComponent())
	return &p
}
