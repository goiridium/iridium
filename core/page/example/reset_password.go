package example

import (
	"errors"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/core/auth/passwordreset"
	"github.com/iridiumgo/iridium/core/auth/user"
	ircontext "github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/page/panel"
	"github.com/iridiumgo/iridium/i18n"
)

// ResetPassword is what the reset password form asks for. Token is the last
// segment of the link's path (<panel>/reset-password/{token}), not a field.
type ResetPassword struct {
	Token                string
	Password             string
	PasswordConfirmation string
}

// ErrResetTokenInvalid is what a Reset callback returns for a token it
// refuses; the page shows that the link is invalid or has expired.
var ErrResetTokenInvalid = passwordreset.ErrInvalidToken

// ResetPasswordPage is a page at <panel>/reset-password/{token} where a user chooses
// a new password with the link the forgot password page sent. By default it
// checks the token with passwordreset.Verify, stores the new password's hash
// through the user type's user.PasswordHashUpdater, and sends the browser to
// the login page, which says the password was reset. A token stops working
// once the password changes, so each link resets once. Refused links count
// per client address (config LoginThrottle MaxFailuresPerAddress), and the
// page is sent with Referrer-Policy: no-referrer and Cache-Control: no-store,
// since its URL holds the token.
type ResetPasswordPage struct {
	*panel.FormPage[ResetPassword]
	card      authCard
	reset     func(ctx *ctxForm.FormSubmit[ResetPassword], in ResetPassword) error
	onSuccess func(ctx *ctxForm.FormSubmit[ResetPassword]) error
	loginPath string
}

// NewResetPasswordPage returns the reset password page with the default
// behaviour.
func NewResetPasswordPage() *ResetPasswordPage {
	batch.RegisterUserType[ResetPassword]()
	p := &ResetPasswordPage{
		card: authCard{
			title:    "auth.reset_password_title",
			subtitle: "auth.reset_password_subtitle",
			submit:   "auth.reset_password",
			links:    []AuthLink{LoginLink()},
		},
		loginPath: LoginPath,
	}
	p.FormPage = panel.NewFormPage[ResetPassword]("reset-password", "reset-password/{token}", p.form())
	p.FormPage.SkipAuth().SkipPanel().Middleware(noStore, noReferrer)
	p.FormPage.View(p.card.viewFn())
	return p
}

// Reset replaces checking the token and storing the new password. Return
// ErrResetTokenInvalid for a token you refuse, ctx.Halt(message) to refuse
// with a message of your own; any other error is logged and the user is told
// the password couldn't be reset. Hash the password with
// context.HashPassword.
func (p *ResetPasswordPage) Reset(fn func(ctx *ctxForm.FormSubmit[ResetPassword], in ResetPassword) error) *ResetPasswordPage {
	p.reset = fn
	return p
}

// OnSuccess replaces what happens once the password is reset: by default the
// browser goes to the login page with a notice.
func (p *ResetPasswordPage) OnSuccess(fn func(ctx *ctxForm.FormSubmit[ResetPassword]) error) *ResetPasswordPage {
	p.onSuccess = fn
	return p
}

// LoginPath sets the login page the user is sent to afterwards, relative to
// the panel. Default LoginPath.
func (p *ResetPasswordPage) LoginPath(path string) *ResetPasswordPage {
	p.loginPath = path
	return p
}

// Links sets the links under the card. Default LoginLink().
func (p *ResetPasswordPage) Links(links ...AuthLink) *ResetPasswordPage {
	p.card.links = links
	return p
}

// Below renders c under the submit button.
func (p *ResetPasswordPage) Below(c templ.Component) *ResetPasswordPage {
	p.card.below = c
	return p
}

func (p *ResetPasswordPage) form() *form.FormDefinitionResolvable[ResetPassword] {
	input := func(name, label string) *components.InputResolvable[ResetPassword, string] {
		return components.NewInputResolvable[ResetPassword, string](name).
			LabelFn(func(ctx *ctxForm.Field[ResetPassword]) string { return i18n.T(ctx, label) }).
			HideRequired()
	}
	return form.NewForm[ResetPassword](nil).
		Schema(
			input("Password", "auth.new_password").Required().Password().MinLength(MinPasswordLength).MaxLength(maxPasswordLength),
			input("PasswordConfirmation", "auth.confirm_password").Required().Password().Same("Password"),
		).
		DisableSuccessNotification().
		Action(p.submit).
		HideFooter()
}

func (p *ResetPasswordPage) submit(ctx *ctxForm.FormSubmit[ResetPassword]) error {
	model, err := ctx.FormModel()
	if err != nil {
		return err
	}
	model.Token = ctx.Param("token")
	// Refused links count per address, so tokens can't be tried endlessly.
	err = ctx.LimitResetLink(func() error {
		var err error
		if p.reset != nil {
			err = p.reset(ctx, *model)
		} else {
			err = resetWithToken(model.Token, model.Password)
		}
		if errors.Is(err, ErrResetTokenInvalid) {
			return ircontext.ErrInvalidCredentials
		}
		return err
	})
	if errors.Is(err, ircontext.ErrTooManyAttempts) {
		notify(ctx, true, "errors.too_many_attempts", "")
		return nil
	}
	if errors.Is(err, ircontext.ErrInvalidCredentials) {
		notify(ctx, true, "auth.reset_link_invalid", "auth.reset_link_invalid_description")
		return nil
	}
	if err != nil {
		return authFailure(ctx, err, "auth.reset_failed")
	}
	if p.onSuccess != nil {
		return p.onSuccess(ctx)
	}
	ctx.HardRedirect(withStatus(p.loginPath, StatusPasswordReset))
	return nil
}

// resetWithToken stores password for the account token was made for.
func resetWithToken(token, password string) error {
	account, err := passwordreset.Verify(token)
	if err != nil {
		return err
	}
	updater, ok := account.(user.PasswordHashUpdater)
	if !ok {
		return errors.New("the user type does not implement user.PasswordHashUpdater, so the reset page can't store a new password")
	}
	hash, err := ircontext.HashPassword(password)
	if err != nil {
		return err
	}
	return updater.UpdatePasswordHash(hash)
}
