//go:generate go run github.com/goiridium/iridium/cmd/alias -type=User
package example

import (
	"errors"
	"net/http"

	"github.com/a-h/templ"
	ircontext "github.com/goiridium/iridium/core/context"
	"github.com/goiridium/iridium/core/context/ctxForm"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/page"
	"github.com/goiridium/iridium/i18n"
)

type User struct {
	Email    string
	Password string
}

// UserLoginPage is a login page at <panel>/login. LoginUser limits failed
// sign-ins outside development (config LoginThrottle); behind a reverse proxy
// or load balancer, list it in config TrustedProxies, or every client shares
// the proxy's address. See docs/authentication.md.
func UserLoginPage() page.IPage {
	return StandaloneFormPage("login", GetLoginForm()).
		SkipAuth().
		SkipPanel().
		ViewFn(func(w http.ResponseWriter, r *http.Request, f *form.FormConcrete) (templ.Component, error) {
			return NewLogin(f).Component(), nil
		})
}

// GetLoginForm is the login form: it signs the user in, or says why it
// couldn't.
func GetLoginForm() *form.FormDefinitionResolvable[User] {
	return Form().
		Schema(
			FormInput("Email").
				HideRequired().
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
			if errors.Is(err, ircontext.ErrTooManyAttempts) {
				notification.New(i18n.T(ctx, "errors.too_many_attempts")).
					Danger().
					Send(ctx)
				return nil
			}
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
