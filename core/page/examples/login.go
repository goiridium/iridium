//go:generate go run github.com/iridiumgo/iridium/cmd/alias -templates=form,rule -type=User -source=./_app/models/user.go
package examples

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium-icons/icon/icons"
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

type LoginPageConfig struct {
	TitleStr             string
	DescriptionStr       string
	IconObj              *icon.Icon
	ImagePathStr         string
	RegisterPathStr      string
	PasswordResetPathStr string
}

type ResolvableLoginPage[T auth.IUser] struct {
	*panel.FormPage[T]
	*LoginPageConfig
}

type ConcreteLoginPage[T auth.IUser] struct {
	*page.BasePage
	*form.FormConcrete
	*LoginPageConfig
}

func NewLoginPage[T auth.IUser]() *ResolvableLoginPage[T] {
	lp := &ResolvableLoginPage[T]{
		FormPage: panel.NewFormPage[T]("login", "/login", GetForm[T]()),
		LoginPageConfig: &LoginPageConfig{
			TitleStr:       "Login",
			DescriptionStr: "Login to your account",
			IconObj:        icons.Anvil,
		},
	}
	lp.CustomMiddleware(middleware.LoginPageMiddleware)
	return lp
}

func GetForm[T auth.IUser]() *form.FormDefinition[T] {
	batch.RegisterUserType[T]()
	driver := drivers.NewGormDriver[T](database.DB)
	return form.NewForm[T]("login").
		Driver(driver).
		Schema(
			components.NewInputResolvable[T]("email").
				Live().
				Email().
				PrefixIcon(icons.Mail).
				ModeEmail().
				Rules(rules.Required[T](), rules.Email[T]()).
				Label("Email"),
			components.NewInputResolvable[T]("password").
				Password().
				PrefixIcon(icons.Key).
				Rules(rules.Required[T]()).
				Label("Password"),
		).
		ActionCallback(func(model *T, ctx *context.FormSubmitContext[T]) error {
			logger.Info("Login form submitted!")
			//m := *model
			// TODO - figure this out... The binding here is wrong. SHould get from model
			_, err := auth2.LoginUser(ctx.Writer, ctx.Request, ctx.Request.Form.Get("email"), ctx.Request.Form.Get("password"))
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

func (fp *ResolvableLoginPage[T]) GetComponent(w http.ResponseWriter, r *http.Request) (templ.Component, error) {
	//comp, _ := fp.Form.ResolveComponentRaw(w, r)
	comp := bootstrap.MustResolveConcreteWithRequest[*form.FormResolvable[T], *form.FormConcrete, *context.FormSubmitContext[T]](
		w, r, resolvers.FormResolverFill, fp.Form,
	)
	return bootstrap.ResolveTypedView(views.PageLogin, comp)
}

func (fp *ResolvableLoginPage[T]) RegisterRoutes(mux wrapper.IMux) {
	networkForm.RegisterRoutesWithView(fp.Form, mux, views.PageLoginForm)
	fp.BasePage.RegisterRoutes(mux, fp.GetComponent)
}

// Setters

func (fp *ResolvableLoginPage[T]) Title(title string) *ResolvableLoginPage[T] {
	fp.TitleStr = title
	return fp
}

func (fp *ResolvableLoginPage[T]) Description(description string) *ResolvableLoginPage[T] {
	fp.DescriptionStr = description
	return fp
}

func (fp *ResolvableLoginPage[T]) Icon(icon *icon.Icon) *ResolvableLoginPage[T] {
	fp.IconObj = icon
	return fp
}

func (fp *ResolvableLoginPage[T]) ImagePath(path string) *ResolvableLoginPage[T] {
	fp.ImagePathStr = path
	return fp
}

func (fp *ResolvableLoginPage[T]) RegisterPath(path string) *ResolvableLoginPage[T] {
	fp.RegisterPathStr = path
	return fp
}

func (fp *ResolvableLoginPage[T]) PasswordResetPath(path string) *ResolvableLoginPage[T] {
	fp.PasswordResetPathStr = path
	return fp
}
