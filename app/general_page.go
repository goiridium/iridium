package app

import "iridium/core/page"

func GeneralPage() page.Page {
	p := page.ComponentPage{
		BasePage: page.BasePage{
			Name: "General Page",
			Slug: "/admin/general-page",
			Icon: "notepad-text",
		},
	}
	p.SetComponent(GeneralPageComponent())
	return &p
}
