//go:generate go run github.com/iridiumgo/iridium/cmd/alias -templates=form,rule -type=User -source=./core/auth/user.go
package examples

import (
	"net/url"

	"github.com/iridiumgo/iridium/core/auth"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/page"
)

type LoginPage struct {
	page.BasePage
	Form *UserForm
}

func NewLoginPage() *LoginPage {
	return &LoginPage{
		BasePage: page.NewBasePage("Login", "login"),
		Form:     GetForm(),
	}
}

func GetForm() *UserForm {
	return Form("login").
		Schema(
			FormInput("email").
				Rules(RuleRequired(), RuleEmail()).
				Label("Email"),
			FormInput("password").
				Rules(RuleRequired(), RuleAlphaNumeric()).
				Label("Password"),
		).
		AfterSave(
			func(data url.Values, ctx *context.FormSubmitContext[auth.User]) error {
				logger.Info("Form saved!")
				logger.Info("%v", data)
				return nil
			})
}
