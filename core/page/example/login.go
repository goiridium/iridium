//go:generate go run github.com/goiridium/iridium/cmd/alias -type=User
package example

import (
	"errors"
	"net/http"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxform"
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
// the proxy's address.
func UserLoginPage() page.IPage {
	return StandaloneFormPage("login", GetLoginForm()).
		SkipAuth().
		SkipPanel().
		ViewFn(func(w http.ResponseWriter, r *http.Request, f *form.FormConcrete) (templ.Component, error) {
			return NewLogin(f).Component(), nil
		})
}

// loginRefused is sent to the page when a sign-in is refused.
const loginRefused = "login-refused"

// GetLoginForm is the login form: it signs the user in, or says why it
// couldn't.
func GetLoginForm() *form.FormDefinitionResolvable[User] {
	return Form().
		Schema(
			// A password manager fills in the fields that say what they hold.
			FormInput("Email").
				LabelFn(translatedLabel("ui.example.email")).
				HideRequired().
				Email().
				Autocomplete("username"),
			FormInput("Password").
				LabelFn(translatedLabel("ui.example.password")).
				HideRequired().
				Password().
				Autocomplete("current-password").
				// A refused password is cleared, ready to be typed again.
				Attributes(templ.Attributes{"x-on:" + loginRefused + ".window": "clear"}),
		).
		DisableSuccessNotification().
		// A refused sign-in keeps the form, with the email typed in it.
		RerenderAfterSubmit().
		Action(func(ctx *ctxform.FormSubmit[User]) error {
			model, modelErr := ctx.FormModel()
			if modelErr != nil {
				return modelErr
			}

			_, err := ctx.LoginUser(model.Email, model.Password)
			switch {
			case errors.Is(err, ctxbase.ErrTooManyAttempts):
				notification.New(i18n.T(ctx, "errors.too_many_attempts")).
					Danger().
					Send(ctx)
				ctx.Trigger(loginRefused, nil)
				return nil
			case errors.Is(err, ctxbase.ErrInvalidCredentials):
				notification.New(i18n.T(ctx, "ui.example.login_failed")).
					Danger().
					// Never which of the two was wrong.
					Description(i18n.T(ctx, "ui.example.wrong_credentials")).
					Send(ctx)
				ctx.Trigger(loginRefused, nil)
				return nil
			case err != nil:
				// The app's users couldn't be looked up, or its guard
				// doesn't take passwords: not the user's mistake.
				return err
			}
			// Back to the page the guest asked for, if it is in the panel.
			if page, ok := ctx.ReturnPage(); ok {
				ctx.HardRedirectRaw(page)
				return nil
			}
			ctx.HardRedirect("/")
			return nil
		}).
		HideFooter()
}

// translatedLabel labels a field in the request's language; a label set at
// startup would be in one language for every user.
func translatedLabel(key string) func(*ctxform.Field[User]) (string, error) {
	return func(ctx *ctxform.Field[User]) (string, error) {
		return i18n.T(ctx, key), nil
	}
}
