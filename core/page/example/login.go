//go:generate go run github.com/iridiumgo/iridium/cmd/alias -type=User
package example

import (
	"errors"
	"net/http"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/config"
	ircontext "github.com/iridiumgo/iridium/core/context"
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

// UserLoginPage is a login page at <panel>/login. In production it blocks a
// client address for a while after too many failed sign-ins (see
// DefaultConfig). Behind a reverse proxy or load balancer, list it in
// DefaultConfig.TrustedProxies before calling UserLoginPage, or every client
// shares the proxy's address.
func UserLoginPage() page.IPage {
	var limiter *IPRateLimiter
	if config.Config.IsProduction() {
		limiter = NewDefaultIPRateLimiter()
	}
	p := FormPage("login", loginForm(limiter)).
		SkipAuth().
		SkipPanel().
		View(func(w http.ResponseWriter, r *http.Request, f *form.FormConcrete) (templ.Component, error) {
			return NewLogin(f).Component(), nil
		})
	if limiter != nil {
		p.Middleware(limiter.BasicIPRateLimiter)
	}
	return p
}

// GetLoginForm is the login form without a limiter.
func GetLoginForm() *form.FormDefinitionResolvable[User] {
	return loginForm(nil)
}

// loginForm signs the user in; with a limiter, each sign-in counts against
// the client's address from the moment it starts, and stays counted when the
// credentials were wrong.
func loginForm(limiter *IPRateLimiter) *form.FormDefinitionResolvable[User] {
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

			failed := false
			if limiter != nil {
				allowed, done := limiter.Begin(ctx.Request)
				if !allowed {
					notification.New(i18n.T(ctx, "errors.too_many_attempts")).
						Danger().
						Send(ctx)
					return nil
				}
				defer func() { done(failed) }()
			}

			_, err := ctx.LoginUser(model.Email, model.Password)
			failed = errors.Is(err, ircontext.ErrInvalidCredentials)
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
