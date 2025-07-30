package app

import (
	"iridium/app/models"
	"iridium/core/form"
	"iridium/core/page"
	"iridium/view/components/fields"
)

type LoginPage struct {
	page.BasePage
	form.ConcreteForm[models.User]
}

func NewLoginPage() *LoginPage {
	return &LoginPage{
		BasePage: page.BasePage{
			Name: "Login Page",
			Slug: "/login",
			Icon: "notepad-text",
		},
		ConcreteForm: *form.NewConcreteForm[models.User](
			"/login",
			fields.NewFormInput[models.User]("Email"),
		),
	}
}
