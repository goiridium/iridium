package example

import (
	"errors"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/core/auth/user"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/page/panel"
	"github.com/iridiumgo/iridium/i18n"
)

// SignUp is what the sign-up form asks for.
type SignUp struct {
	Name                 string
	Email                string
	Password             string
	PasswordConfirmation string
}

// MinPasswordLength is the shortest password the sign-up and reset pages
// accept.
const MinPasswordLength = 8

// SignUpPage is a sign-up page at <panel>/sign-up. Its register callback
// creates the account; by default the new account is then signed in and the
// browser goes to RedirectTo.
type SignUpPage struct {
	*panel.FormPage[SignUp]
	card       authCard
	register   func(ctx *ctxForm.FormSubmit[SignUp], in SignUp) (user.IUser, error)
	onSuccess  func(ctx *ctxForm.FormSubmit[SignUp], u user.IUser) error
	redirectTo string
}

// NewSignUpPage returns a sign-up page that creates accounts with register.
// register stores the account (hash in.Password with context.HashPassword;
// never store it as it is) and returns it. To refuse with a message for the
// user, such as an email already in use, return ctx.Halt(message); any other
// error is logged and the user is told the account couldn't be created.
// Return a nil account and no error when the account can't sign in yet (it
// must confirm its email first, say): the page then goes to the login page,
// which says the account was created.
//
// Outside development, each client address may submit config LoginThrottle
// MaxSignUpsPerAddress sign-ups (5) per Window.
//
// The form checks that the name and email are given, the email looks like
// one, the password is at least MinPasswordLength characters, and the
// confirmation matches it.
func NewSignUpPage(register func(ctx *ctxForm.FormSubmit[SignUp], in SignUp) (user.IUser, error)) *SignUpPage {
	batch.RegisterUserType[SignUp]()
	p := &SignUpPage{
		card: authCard{
			title:    "auth.sign_up_title",
			subtitle: "auth.sign_up_subtitle",
			submit:   "auth.sign_up",
		},
		register:   register,
		redirectTo: "/",
	}
	p.FormPage = panel.NewFormPage[SignUp]("sign-up", "sign-up", p.form())
	p.FormPage.SkipAuth().SkipPanel().Middleware(noStore)
	p.FormPage.View(p.card.viewFn())
	return p
}

// OnSuccess replaces what happens once register has created the account: by
// default the account is signed in (ctx.StartUserSession) and the browser
// goes to RedirectTo. u is nil when register returned no account.
func (p *SignUpPage) OnSuccess(fn func(ctx *ctxForm.FormSubmit[SignUp], u user.IUser) error) *SignUpPage {
	p.onSuccess = fn
	return p
}

// RedirectTo sets where a new account goes once signed in, relative to the
// panel. Default "/".
func (p *SignUpPage) RedirectTo(path string) *SignUpPage {
	p.redirectTo = path
	return p
}

// Links sets the links under the card, such as LoginLink().
func (p *SignUpPage) Links(links ...AuthLink) *SignUpPage {
	p.card.links = links
	return p
}

// Below renders c under the submit button.
func (p *SignUpPage) Below(c templ.Component) *SignUpPage {
	p.card.below = c
	return p
}

func (p *SignUpPage) form() *form.FormDefinitionResolvable[SignUp] {
	return form.NewForm[SignUp](nil).
		Schema(
			signUpInput("Name", "auth.name").Required().MaxLength(255),
			signUpInput("Email", "auth.email").Required().Email().MaxLength(255),
			signUpInput("Password", "auth.password").Required().Password().MinLength(MinPasswordLength).MaxLength(maxPasswordLength),
			signUpInput("PasswordConfirmation", "auth.confirm_password").Required().Password().Same("Password"),
		).
		DisableSuccessNotification().
		Action(p.submit).
		HideFooter()
}

// maxPasswordLength matches the longest password LoginUser checks.
const maxPasswordLength = 1024

func signUpInput(name, label string) *components.InputResolvable[SignUp, string] {
	return components.NewInputResolvable[SignUp, string](name).
		LabelFn(func(ctx *ctxForm.Field[SignUp]) string { return i18n.T(ctx, label) }).
		HideRequired()
}

func (p *SignUpPage) submit(ctx *ctxForm.FormSubmit[SignUp]) error {
	model, err := ctx.FormModel()
	if err != nil {
		return err
	}
	if !ctx.AllowSignUp() {
		notify(ctx, true, "errors.too_many_attempts", "")
		return nil
	}
	if p.register == nil {
		return authFailure(ctx, errors.New("the sign-up page has no register callback"), "auth.sign_up_failed")
	}
	account, err := p.register(ctx, *model)
	if err != nil {
		return authFailure(ctx, err, "auth.sign_up_failed")
	}
	if p.onSuccess != nil {
		return p.onSuccess(ctx, account)
	}
	if user.IsNil(account) {
		ctx.HardRedirect(withStatus(LoginPath, StatusAccountCreated))
		return nil
	}
	if err := ctx.StartUserSession(account); err != nil {
		return authFailure(ctx, err, "auth.sign_up_failed")
	}
	ctx.HardRedirect(p.redirectTo)
	return nil
}
