package app

import "iridium/core/page"

func GetLoginPage() *page.RawPage {
	p := &page.RawPage{
		BasePage: page.BasePage{
			Name: "Login Page",
			Slug: "/login",
			Icon: "notepad-text",
		},
	}
	p.SetComponent(Login())
	return p
}
