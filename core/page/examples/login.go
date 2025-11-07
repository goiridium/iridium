//go:generate go run github.com/iridiumgo/iridium/cmd/alias -templates=form,rule -type=User -source=./_app/models/user.go
package examples

import (
	"net/http"
	"net/url"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/auth"
	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver/database"
	"github.com/iridiumgo/iridium/core/driver/drivers"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/notification"
	"github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/core/page/panel"
	"github.com/iridiumgo/iridium/core/rules"
	auth2 "github.com/iridiumgo/iridium/network/auth"
	networkForm "github.com/iridiumgo/iridium/network/core/form"
	"github.com/iridiumgo/iridium/network/middleware"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type LoginPage[T auth.IUser] struct {
	*panel.FormPage[T]
}

func NewLoginPage[T auth.IUser]() page.IPage {
	lp := &LoginPage[T]{
		FormPage: panel.NewFormPage[T]("login", "/login", GetForm[T]()),
	}
	lp.CustomMiddleware(middleware.LoginPageMiddleware)
	return lp
}

func GetForm[T any]() *form.FormDefinition[T] {
	batch.RegisterUserType[T]()
	driver := drivers.NewGormDriver[T](database.DB)
	return form.NewForm[T]("login").
		Driver(driver).
		Schema(
			components.NewInputResolvable[T]("email").
				Live().
				Rules(rules.Required[T](), rules.Email[T]()).
				Label("Email"),
			components.NewInputResolvable[T]("password").
				Password().
				Rules(rules.Required[T](), rules.AlphaNumeric[T]()).
				Label("Password"),
		).
		ActionCallback(func(ctx *context.FormSubmitContext[T], data url.Values) error {
			logger.Info("Login form submitted!")
			_, err := auth2.LoginUser(ctx.Writer, ctx.Request, data.Get("email"), data.Get("password"))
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

func (fp *LoginPage[T]) GetComponent(w http.ResponseWriter, r *http.Request) (templ.Component, error) {
	//comp, _ := fp.Form.ResolveComponentRaw(w, r)
	comp := bootstrap.MustResolveConcreteWithRequest[*form.FormResolvable[T], *form.FormConcrete, *context.FormSubmitContext[T]](
		w, r, resolvers.FormResolverFill, fp.Form,
	)
	return bootstrap.ResolveTypedView(views.PageLogin, comp)
}

func (fp *LoginPage[T]) RegisterRoutes(mux wrapper.IMux) {
	networkForm.RegisterRoutesWithView(fp.Form, mux, views.PageLoginForm)
	fp.BasePage.RegisterRoutes(mux, fp.GetComponent)
}
