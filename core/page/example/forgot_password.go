package example

import (
	"errors"
	"net/url"
	"strings"
	"time"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/core/auth/passwordreset"
	"github.com/iridiumgo/iridium/core/auth/user"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/page/panel"
	"github.com/iridiumgo/iridium/i18n"
)

// ForgotPassword is what the forgot password form asks for.
type ForgotPassword struct {
	Email string
}

// ResetRequest is a password reset link to send.
type ResetRequest struct {
	// User is the account the link resets.
	User user.IUser
	// Token is the reset token (passwordreset.NewToken).
	Token string
	// Path is the reset page's path with the token, such as
	// /admin/reset-password/<token>. Prefix it with your app's public origin
	// from your own configuration. Never build the origin from the request's
	// Host header: a client chooses it, and could have the link point at
	// their own server.
	Path string
}

// forgotPasswordMinDuration is the least time a reset request takes, so the
// answer for an unknown email takes as long as one that sends a link.
const forgotPasswordMinDuration = 750 * time.Millisecond

// ForgotPasswordPage is a page at <panel>/forgot-password where a user asks
// for a password reset link. It answers the same way whether or not an
// account has the email, so it doesn't show which accounts exist.
type ForgotPasswordPage struct {
	*panel.FormPage[ForgotPassword]
	card      authCard
	send      func(ctx *ctxForm.FormSubmit[ForgotPassword], req ResetRequest) error
	findUser  func(ctx *ctxForm.FormSubmit[ForgotPassword], email string) (user.IUser, error)
	onSent    func(ctx *ctxForm.FormSubmit[ForgotPassword]) error
	resetPath string
	tokenTTL  time.Duration
}

// NewForgotPasswordPage returns a forgot password page that sends links with
// send. For an email that belongs to an account, the page makes a token
// (passwordreset.NewToken, lasting passwordreset.DefaultTTL) and calls send;
// for one that doesn't, it calls nothing. Either way the user sees the same
// message, even when send fails (the error is logged), and the answer takes at least 750 ms. Queue the email in send
// rather than sending it while the user waits: a slow send would otherwise
// show that the account exists.
//
// Requests are limited per email and client address (config LoginThrottle
// MaxResetRequests and MaxFailuresPerAddress) outside development.
func NewForgotPasswordPage(send func(ctx *ctxForm.FormSubmit[ForgotPassword], req ResetRequest) error) *ForgotPasswordPage {
	batch.RegisterUserType[ForgotPassword]()
	p := &ForgotPasswordPage{
		card: authCard{
			title:    "auth.forgot_password_title",
			subtitle: "auth.forgot_password_subtitle",
			submit:   "auth.send_reset_link",
			links:    []AuthLink{LoginLink()},
		},
		send:      send,
		resetPath: ResetPasswordPath,
	}
	p.FormPage = panel.NewFormPage[ForgotPassword]("forgot-password", "forgot-password", p.form())
	p.FormPage.SkipAuth().SkipPanel().Middleware(noStore)
	p.FormPage.View(p.card.viewFn())
	return p
}

// FindUser replaces how the account is found from the email: by default the
// registered user type's GetByIdentifier. Return a nil account, or an error,
// when there is none; either way the user sees the usual message.
func (p *ForgotPasswordPage) FindUser(fn func(ctx *ctxForm.FormSubmit[ForgotPassword], email string) (user.IUser, error)) *ForgotPasswordPage {
	p.findUser = fn
	return p
}

// OnSent replaces the answer once the request is handled, whether or not a
// link was sent: by default a toast saying a link was sent if the account
// exists. Say the same thing either way.
func (p *ForgotPasswordPage) OnSent(fn func(ctx *ctxForm.FormSubmit[ForgotPassword]) error) *ForgotPasswordPage {
	p.onSent = fn
	return p
}

// ResetPath sets the reset page the link points at, relative to the panel;
// the token is added as a last path segment. Default ResetPasswordPath.
func (p *ForgotPasswordPage) ResetPath(path string) *ForgotPasswordPage {
	p.resetPath = path
	return p
}

// TokenTTL sets how long a link works. Default passwordreset.DefaultTTL.
func (p *ForgotPasswordPage) TokenTTL(ttl time.Duration) *ForgotPasswordPage {
	p.tokenTTL = ttl
	return p
}

// Links sets the links under the card. Default LoginLink().
func (p *ForgotPasswordPage) Links(links ...AuthLink) *ForgotPasswordPage {
	p.card.links = links
	return p
}

// Below renders c under the submit button.
func (p *ForgotPasswordPage) Below(c templ.Component) *ForgotPasswordPage {
	p.card.below = c
	return p
}

func (p *ForgotPasswordPage) form() *form.FormDefinitionResolvable[ForgotPassword] {
	return form.NewForm[ForgotPassword](nil).
		Schema(
			components.NewInputResolvable[ForgotPassword, string]("Email").
				LabelFn(func(ctx *ctxForm.Field[ForgotPassword]) string { return i18n.T(ctx, "auth.email") }).
				HideRequired().
				Required().
				Email().
				MaxLength(255),
		).
		DisableSuccessNotification().
		Action(p.submit).
		HideFooter()
}

func (p *ForgotPasswordPage) submit(ctx *ctxForm.FormSubmit[ForgotPassword]) error {
	defer padUntil(time.Now(), forgotPasswordMinDuration)
	model, err := ctx.FormModel()
	if err != nil {
		return err
	}
	email := strings.TrimSpace(model.Email)
	if !ctx.AllowPasswordResetRequest(email) {
		notify(ctx, true, "errors.too_many_attempts", "")
		return nil
	}
	if err := p.sendLink(ctx, email); err != nil {
		// Only an existing account reaches send, so a failure answers like a
		// success: anything else would show that the account exists.
		logger.Error("The forgot password page couldn't send a reset link: %v", err)
	}
	if p.onSent != nil {
		return p.onSent(ctx)
	}
	notify(ctx, false, "auth.reset_link_sent", "auth.reset_link_sent_description")
	return nil
}

// sendLink sends a link when email belongs to an account. An unknown email is
// not an error.
func (p *ForgotPasswordPage) sendLink(ctx *ctxForm.FormSubmit[ForgotPassword], email string) error {
	if p.send == nil {
		return errors.New("the forgot password page has no send callback")
	}
	account, err := p.find(ctx, email)
	if errors.Is(err, user.ErrNoUserType) {
		return err
	}
	if err != nil || user.IsNil(account) {
		return nil
	}
	token, err := passwordreset.NewToken(account, p.tokenTTL)
	if err != nil {
		return err
	}
	return p.send(ctx, ResetRequest{
		User:  account,
		Token: token,
		Path:  panelURL(ctx.GetPanelPath(), p.resetPath) + "/" + url.PathEscape(token),
	})
}

func (p *ForgotPasswordPage) find(ctx *ctxForm.FormSubmit[ForgotPassword], email string) (user.IUser, error) {
	if p.findUser != nil {
		return p.findUser(ctx, email)
	}
	if user.UserFactory == nil {
		return nil, user.ErrNoUserType
	}
	factory := user.UserFactory()
	if user.IsNil(factory) {
		return nil, user.ErrNoUserType
	}
	return factory.GetByIdentifier(email)
}
