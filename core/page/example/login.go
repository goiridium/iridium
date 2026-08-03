//go:generate go run github.com/iridiumgo/iridium/cmd/alias -type=User
package example

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/notification"
	"github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/i18n"
)

type User struct {
	Email    string
	Password string
}

func UserLoginPage() page.IPage {
	p := FormPage("login", GetLoginForm()).
		SkipAuth().
		SkipPanel().
		View(func(w http.ResponseWriter, r *http.Request, f *form.FormConcrete) (templ.Component, error) {
			return NewLogin(f).Component(), nil
		})
	if config.Config.IsProduction() {
		limiter := NewDefaultIPRateLimiter()
		p.CustomMiddleware(func(handler http.Handler) http.Handler {
			return limiter.BasicIPRateLimiter(handler)
		})
	}
	return p
}

func GetLoginForm() *form.FormDefinitionResolvable[User] {
	return Form().
		Schema(
			FormInput("Email").
				HideRequired().
				Live().
				Email(),
			FormInput("Password").
				HideRequired().
				Password(),
		).
		DisableSuccessNotification().
		Action(func(ctx *ctxForm.FormSubmit[User]) error {
			model, modelErr := ctx.FormModel()
			if modelErr != nil {
				return modelErr

			}

			_, err := ctx.LoginUser(model.Email, model.Password)
			if err != nil {
				notification.New(i18n.T(ctx, "ui.example.login_failed")).
					Danger().
					Description(i18n.T(ctx, "ui.example.try_again")).
					Send(ctx)
				return nil
			}
			ctx.HardRedirect("/")
			return nil
		}).
		HideFooter()
}
