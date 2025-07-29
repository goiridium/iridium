package app

import "iridium/core/page"

func GeneralPage() page.Page {
	p := page.ComponentPage{
		BasePage: page.BasePage{
			Name: "general_page",
			Slug: "/admin/general-page",
		},
	}
	p.SetComponent(GeneralPageComponent())
	return &p
}
