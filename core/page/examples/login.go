//go:generate go run github.com/iridiumgo/iridium/cmd/alias -templates=form,rule -type=User -source=./core/auth/user.go
package examples

import (
	"net/http"
	"net/url"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/auth"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver/database"
	"github.com/iridiumgo/iridium/core/driver/drivers"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/notification"
	"github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/core/page/panel"
	auth2 "github.com/iridiumgo/iridium/network/auth"
)

func NewLoginPage() page.IPage {
	return panel.NewFormPage[auth.User]("login", "/login", GetForm())
}

func GetForm() *form.FormDefinition[auth.User] {
	batch.RegisterUserType[auth.User]()
	driver := drivers.NewGormDriver[auth.User](database.DB)
	return form.NewForm[auth.User]("login").
		Driver(driver).
		Schema(
			FormInput("email").
				Live().
				Rules(RuleRequired(), RuleEmail()).
				Label("Email"),
			FormInput("password").
				Live().
				Password().
				Rules(RuleRequired(), RuleAlphaNumeric()).
				Label("Password"),
		).
		ActionCallback(func(ctx *context.FormSubmitContext[auth.User], data url.Values) error {
			logger.Info("Login form submitted!")
			_, err := auth2.LoginUser(database.DB, core.Store, ctx.Writer, ctx.Request, data.Get("email"), data.Get("password"))
			if err != nil {
				notification.NewNotification("Could not login").
					Type(notification.Danger).
					Position(notification.TopRight).
					Description("Your information was incorrect. Please try again.").
					Send(ctx.Writer)
				return nil
			}
			ctx.GetWriter().Header().Set("Location", "/admin")
			ctx.GetWriter().WriteHeader(http.StatusFound)
			return nil
		})

}
