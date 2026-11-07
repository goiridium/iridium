package example

import (
	"errors"
	"strconv"
	"time"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/core/auth/totp"
	"github.com/iridiumgo/iridium/core/auth/user"
	ircontext "github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/page/panel"
	"github.com/iridiumgo/iridium/i18n"
)

// TwoFactor is what the two-factor form asks for.
type TwoFactor struct {
	Code string
}

// TwoFactorPage is a page at <panel>/two-factor where a user whose password
// the login page accepted gives their second factor. It completes the sign-in
// the login page began (ctx.CompleteTwoFactor), which must happen within
// context.TwoFactorTimeout; wrong codes are limited per account (config
// LoginThrottle MaxSecondFactorFailures).
//
// By default a code is checked as an authenticator app code against the
// user type's user.TOTPUser secret, and each code is accepted once (see
// user.TOTPCounterStore). Verify replaces the check, for codes sent
// by email or text, or to accept recovery codes too.
type TwoFactorPage struct {
	*panel.FormPage[TwoFactor]
	card       authCard
	verify     func(ctx *ctxForm.FormSubmit[TwoFactor], u user.IUser, code string) (bool, error)
	onSuccess  func(ctx *ctxForm.FormSubmit[TwoFactor], u user.IUser) error
	redirectTo string
	loginPath  string
}

// NewTwoFactorPage returns the two-factor page with the default behaviour.
func NewTwoFactorPage() *TwoFactorPage {
	batch.RegisterUserType[TwoFactor]()
	p := &TwoFactorPage{
		card: authCard{
			title:    "auth.two_factor_title",
			subtitle: "auth.two_factor_subtitle",
			submit:   "auth.verify",
			links:    []AuthLink{LoginLink()},
		},
		redirectTo: "/",
		loginPath:  LoginPath,
	}
	p.FormPage = panel.NewFormPage[TwoFactor]("two-factor", "two-factor", p.form())
	p.FormPage.SkipAuth().SkipPanel().Middleware(noStore)
	p.FormPage.View(p.card.viewFn())
	return p
}

// Verify replaces the code check. fn reports whether code is right for u; an
// error is logged and not counted as a wrong code. A code an authenticator
// app shows stays right for its whole window, so to refuse one used before,
// remember the last code accepted per account.
func (p *TwoFactorPage) Verify(fn func(ctx *ctxForm.FormSubmit[TwoFactor], u user.IUser, code string) (bool, error)) *TwoFactorPage {
	p.verify = fn
	return p
}

// OnSuccess replaces what happens once the user is signed in: by default the
// browser goes to RedirectTo.
func (p *TwoFactorPage) OnSuccess(fn func(ctx *ctxForm.FormSubmit[TwoFactor], u user.IUser) error) *TwoFactorPage {
	p.onSuccess = fn
	return p
}

// RedirectTo sets where a signed-in user goes, relative to the panel.
// Default "/".
func (p *TwoFactorPage) RedirectTo(path string) *TwoFactorPage {
	p.redirectTo = path
	return p
}

// LoginPath sets the login page a user whose sign-in expired is sent back
// to, relative to the panel. Default LoginPath.
func (p *TwoFactorPage) LoginPath(path string) *TwoFactorPage {
	p.loginPath = path
	return p
}

// Links sets the links under the card. Default LoginLink().
func (p *TwoFactorPage) Links(links ...AuthLink) *TwoFactorPage {
	p.card.links = links
	return p
}

// Below renders c under the submit button.
func (p *TwoFactorPage) Below(c templ.Component) *TwoFactorPage {
	p.card.below = c
	return p
}

func (p *TwoFactorPage) form() *form.FormDefinitionResolvable[TwoFactor] {
	return form.NewForm[TwoFactor](nil).
		Schema(
			components.NewInputResolvable[TwoFactor, string]("Code").
				LabelFn(func(ctx *ctxForm.Field[TwoFactor]) string { return i18n.T(ctx, "auth.code") }).
				HideRequired().
				Required().
				ModeNumeric().
				MaxLength(64),
		).
		DisableSuccessNotification().
		Action(p.submit).
		HideFooter()
}

func (p *TwoFactorPage) submit(ctx *ctxForm.FormSubmit[TwoFactor]) error {
	model, err := ctx.FormModel()
	if err != nil {
		return err
	}
	account, err := ctx.CompleteTwoFactor(func(u user.IUser) (bool, error) {
		if p.verify != nil {
			return p.verify(ctx, u, model.Code)
		}
		return verifyTOTP(u, model.Code)
	})
	switch {
	case errors.Is(err, ircontext.ErrNoPendingSignIn):
		ctx.HardRedirect(withStatus(p.loginPath, StatusSignInExpired))
		return nil
	case errors.Is(err, ircontext.ErrTooManyAttempts):
		notify(ctx, true, "errors.too_many_attempts", "")
		return nil
	case errors.Is(err, ircontext.ErrInvalidCredentials):
		notify(ctx, true, "auth.code_invalid", "ui.example.try_again")
		return nil
	case err != nil:
		return authFailure(ctx, err, "auth.something_went_wrong")
	}
	if p.onSuccess != nil {
		return p.onSuccess(ctx, account)
	}
	ctx.HardRedirect(p.redirectTo)
	return nil
}

// usedCodes remembers the codes accounts without a TOTPCounterStore used.
var usedCodes = totp.NewReplayGuard()

// verifyTOTP checks code against the account's authenticator app secret and
// accepts each code once: a code at or below the account's last accepted one
// is refused, through the account's user.TOTPCounterStore or, without one, in
// memory.
func verifyTOTP(u user.IUser, code string) (bool, error) {
	holder, ok := u.(user.TOTPUser)
	if !ok {
		return false, errors.New("the user type does not implement user.TOTPUser and the two-factor page has no Verify callback")
	}
	secret := holder.GetTOTPSecret()
	if secret == "" {
		return false, errors.New("the account has two-factor sign-in enabled but no authenticator secret")
	}
	counter, ok := totp.Match(code, secret, time.Now())
	if !ok {
		return false, nil
	}
	if store, ok := u.(user.TOTPCounterStore); ok {
		if counter <= store.LastTOTPCounter() {
			return false, nil
		}
		return true, store.SetLastTOTPCounter(counter)
	}
	return usedCodes.Use(strconv.FormatUint(uint64(u.GetID()), 10), counter), nil
}
