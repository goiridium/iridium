//go:generate go run github.com/iridiumgo/iridium/cmd/alias -type=User
package example

import (
	"errors"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/auth/user"
	ircontext "github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/core/page/panel"
	"github.com/iridiumgo/iridium/i18n"
)

type User struct {
	Email    string
	Password string
}

// UserLoginPage is a login page at <panel>/login with the default behaviour:
// NewLoginPage with no options.
func UserLoginPage() page.IPage {
	return NewLoginPage()
}

// LoginPage is a login page at <panel>/login. Each step of a sign-in can be
// replaced: Authenticate checks the credentials, OnSuccess runs once the user
// is signed in, OnFailure answers a refused sign-in.
//
// An account whose user type implements user.TwoFactorUser and reports
// TwoFactorEnabled is not signed in: the page begins a two-factor sign-in
// (ctx.BeginTwoFactor) and sends the browser to TwoFactorPath, so serve
// NewTwoFactorPage beside it.
//
// The default check, ctx.CheckCredentials, limits failed sign-ins outside
// development (config LoginThrottle); behind a reverse proxy or load
// balancer, list it in config TrustedProxies, or every client shares the
// proxy's address. See docs/authentication.md.
type LoginPage struct {
	*panel.FormPage[User]
	card          authCard
	authenticate  func(ctx *ctxForm.FormSubmit[User], in User) (user.IUser, error)
	onSuccess     func(ctx *ctxForm.FormSubmit[User], u user.IUser) error
	onFailure     func(ctx *ctxForm.FormSubmit[User], err error) error
	redirectTo    string
	twoFactorPath string
}

// NewLoginPage returns the login page with the default behaviour.
func NewLoginPage() *LoginPage {
	p := &LoginPage{
		card: authCard{
			title:    "ui.example.welcome_back",
			subtitle: "ui.example.sign_in_subtitle",
			submit:   "ui.example.login",
		},
		redirectTo:    "/",
		twoFactorPath: TwoFactorPath,
	}
	p.FormPage = FormPage("login", p.form())
	p.FormPage.SkipAuth().SkipPanel().Middleware(noStore)
	p.FormPage.View(p.card.viewFn())
	return p
}

// Authenticate replaces the credential check. fn returns the account the
// credentials belong to, or an error: return ircontext.ErrInvalidCredentials
// for wrong credentials, which counts against the sign-in limits; any other
// error is answered as a failed sign-in. fn runs under ctx.LimitSignIn, so
// the limits and timing of the default check still apply. It must not sign the user in itself; the page does,
// or begins a two-factor sign-in.
func (p *LoginPage) Authenticate(fn func(ctx *ctxForm.FormSubmit[User], in User) (user.IUser, error)) *LoginPage {
	p.authenticate = fn
	return p
}

// OnSuccess replaces what happens once the user is signed in: by default the
// browser goes to RedirectTo.
func (p *LoginPage) OnSuccess(fn func(ctx *ctxForm.FormSubmit[User], u user.IUser) error) *LoginPage {
	p.onSuccess = fn
	return p
}

// OnFailure replaces the answer to a refused sign-in: by default a toast
// saying the sign-in failed, or that there were too many attempts.
func (p *LoginPage) OnFailure(fn func(ctx *ctxForm.FormSubmit[User], err error) error) *LoginPage {
	p.onFailure = fn
	return p
}

// RedirectTo sets where a signed-in user goes, relative to the panel.
// Default "/".
func (p *LoginPage) RedirectTo(path string) *LoginPage {
	p.redirectTo = path
	return p
}

// TwoFactorPath sets where an account that needs a second factor goes,
// relative to the panel. Default TwoFactorPath.
func (p *LoginPage) TwoFactorPath(path string) *LoginPage {
	p.twoFactorPath = path
	return p
}

// Links sets the links under the card, such as ForgotPasswordLink() and
// SignUpLink(). There are none by default, so the page never links to a page
// the app doesn't serve.
func (p *LoginPage) Links(links ...AuthLink) *LoginPage {
	p.card.links = links
	return p
}

// Below renders c under the submit button, for another way to sign in, such
// as a passkey button (see docs/authentication.md).
func (p *LoginPage) Below(c templ.Component) *LoginPage {
	p.card.below = c
	return p
}

// GetLoginForm is the default login form: it signs the user in, or says why
// it couldn't.
func GetLoginForm() *form.FormDefinitionResolvable[User] {
	return NewLoginPage().form()
}

func (p *LoginPage) form() *form.FormDefinitionResolvable[User] {
	return Form().
		Schema(
			FormInput("Email").
				LabelFn(func(ctx *ctxForm.Field[User]) string { return i18n.T(ctx, "auth.email") }).
				HideRequired().
				Email(),
			FormInput("Password").
				LabelFn(func(ctx *ctxForm.Field[User]) string { return i18n.T(ctx, "auth.password") }).
				HideRequired().
				Password(),
		).
		DisableSuccessNotification().
		Action(p.submit).
		HideFooter()
}

func (p *LoginPage) submit(ctx *ctxForm.FormSubmit[User]) error {
	model, err := ctx.FormModel()
	if err != nil {
		return err
	}

	var account user.IUser
	if p.authenticate != nil {
		// An app's own check keeps the sign-in limits and timing.
		account, err = ctx.LimitSignIn(model.Email, func() (user.IUser, error) {
			return p.authenticate(ctx, *model)
		})
	} else {
		account, err = ctx.CheckCredentials(model.Email, model.Password)
	}
	if err != nil {
		var halt *form.HaltError
		if errors.As(err, &halt) {
			return err
		}
		if p.onFailure != nil {
			return p.onFailure(ctx, err)
		}
		if errors.Is(err, ircontext.ErrTooManyAttempts) {
			notify(ctx, true, "errors.too_many_attempts", "")
			return nil
		}
		notify(ctx, true, "ui.example.login_failed", "ui.example.try_again")
		return nil
	}

	if second, ok := account.(user.TwoFactorUser); ok && second.TwoFactorEnabled() {
		if err := ctx.BeginTwoFactor(account); err != nil {
			return authFailure(ctx, err, "auth.something_went_wrong")
		}
		ctx.HardRedirect(p.twoFactorPath)
		return nil
	}

	if err := ctx.StartUserSession(account); err != nil {
		return authFailure(ctx, err, "auth.something_went_wrong")
	}
	if p.onSuccess != nil {
		return p.onSuccess(ctx, account)
	}
	ctx.HardRedirect(p.redirectTo)
	return nil
}
