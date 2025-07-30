package app

import (
	"iridium/app/models"
	"iridium/core/context"
	"iridium/core/page"
)

type LoginPage struct {
	page.FormPage[models.User]
}

func NewLoginPage() *LoginPage {
	return &LoginPage{
		FormPage: page.FormPage[models.User]{
			BasePage: page.BasePage{
				Name: "Login Page",
				Slug: "/login",
				Icon: "notepad-text",
			},
			ActionCallback: func(ctx context.FormSubmitContext[models.User], data map[string]string) {

			},
			DataCallback: func(ctx context.FormSubmitContext[models.User]) map[string]string {
				return map[string]string{}
			},
		},
	}
}
