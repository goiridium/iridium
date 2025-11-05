//go:generate go run github.com/iridiumgo/iridium/cmd/alias -templates=form,rule -type=User -source=./core/auth/user.go
package examples

import (
	"net/http"
	"net/url"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/bootstrap/views"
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
	networkForm "github.com/iridiumgo/iridium/network/core/form"
	"github.com/iridiumgo/iridium/network/middleware"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type LoginPage struct {
	*panel.FormPage[auth.User]
}

func NewLoginPage() page.IPage {
	lp := &LoginPage{
		FormPage: panel.NewFormPage[auth.User]("login", "/login", GetForm()),
	}
	lp.CustomMiddleware(middleware.LoginPageMiddleware)
	return lp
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
				return err
			}
			ctx.GetWriter().Header().Set("HX-Redirect", "/admin")
			ctx.GetWriter().WriteHeader(http.StatusOK)
			return nil
		})
}

func (fp *LoginPage) GetComponent(w http.ResponseWriter, r *http.Request) (templ.Component, error) {
	comp, _ := fp.Form.ResolveComponentRaw(w, r)
	BasePageInstance := &page.BasePageInstance{
		Name:    fp.Name,
		Slug:    fp.Slug,
		Content: comp,
	}
	return bootstrap.ResolveTypedView(views.PageLogin, BasePageInstance)
}

func (fp *LoginPage) RegisterRoutes(mux wrapper.IMux) {
	networkForm.RegisterRoutes(fp.Form, mux)
	fp.BasePage.RegisterRoutes(mux, fp.GetComponent)
}
