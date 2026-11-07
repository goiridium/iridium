package example

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/notification"
	"github.com/iridiumgo/iridium/i18n"
)

// Paths the sign-in pages serve and link to, relative to their panel.
const (
	LoginPath          = "/login"
	SignUpPath         = "/sign-up"
	ForgotPasswordPath = "/forgot-password"
	ResetPasswordPath  = "/reset-password"
	TwoFactorPath      = "/two-factor"
)

// AuthLink is a link under a sign-in card. Label is a translation key or
// text; Path is relative to the page's panel unless it starts with a scheme
// (https://...). Links are sanitised as templ.URL does: a javascript: link
// renders as about:invalid.
type AuthLink struct {
	Label string
	Path  string
}

// Link is a link under a sign-in card to path, relative to the panel.
func Link(label, path string) AuthLink { return AuthLink{Label: label, Path: path} }

// ForgotPasswordLink links to the forgot password page.
func ForgotPasswordLink() AuthLink { return Link("auth.forgot_password_link", ForgotPasswordPath) }

// SignUpLink links to the sign-up page.
func SignUpLink() AuthLink { return Link("auth.sign_up_link", SignUpPath) }

// LoginLink links back to the login page.
func LoginLink() AuthLink { return Link("auth.back_to_login", LoginPath) }

func (l AuthLink) href(panelPath string) string {
	if strings.Contains(l.Path, "://") {
		return l.Path
	}
	return panelURL(panelPath, l.Path)
}

// panelURL joins a panel's path and a path within it.
func panelURL(panelPath, path string) string {
	return strings.TrimRight(panelPath, "/") + "/" + strings.TrimLeft(path, "/")
}

// noStore keeps sign-in pages and their answers out of browser and proxy
// caches, so a shared computer's back button or a cache doesn't show what was
// typed or a reset link's page.
func noStore(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

// noReferrer stops the browser sending the page's URL, which holds a reset
// token, to anything the page loads or links to.
func noReferrer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Referrer-Policy", "no-referrer")
		next.ServeHTTP(w, r)
	})
}

// authCard holds what a sign-in page shows around its form.
type authCard struct {
	title, subtitle, submit string
	below                   templ.Component
	links                   []AuthLink
}

// Statuses a sign-in page is sent to with ?status=, and the notice each
// shows. A toast sent before a full-page redirect would be lost, so pages
// that finish by going to another say what happened this way. Only these
// values show anything.
const (
	StatusPasswordReset  = "password-reset"
	StatusAccountCreated = "account-created"
	StatusSignInExpired  = "sign-in-expired"
)

var statusNotices = map[string]string{
	StatusPasswordReset:  "auth.password_reset_notice",
	StatusAccountCreated: "auth.account_created_notice",
	StatusSignInExpired:  "auth.sign_in_expired_notice",
}

// withStatus adds ?status= to a panel-relative path.
func withStatus(path, status string) string {
	return path + "?status=" + status
}

func (c *authCard) view(f *form.FormConcrete, r *http.Request) templ.Component {
	notice := ""
	if r != nil {
		notice = statusNotices[r.URL.Query().Get("status")]
	}
	return AuthCard{
		Notice:      notice,
		Form:        f,
		Title:       c.title,
		Subtitle:    c.subtitle,
		SubmitLabel: c.submit,
		Below:       c.below,
		Links:       c.links,
	}.Component()
}

// viewFn is the FormPage view that renders the card as it is when the page
// is requested, so options set after the page was built apply.
func (c *authCard) viewFn() func(http.ResponseWriter, *http.Request, *form.FormConcrete) (templ.Component, error) {
	return func(_ http.ResponseWriter, r *http.Request, f *form.FormConcrete) (templ.Component, error) {
		return c.view(f, r), nil
	}
}

// authFailure answers an error from an app's callback. A halt (ctx.Halt) has
// already shown its message and passes through; any other error is logged and
// the user sees the message under key, since an internal error must not reach
// them.
func authFailure[T core.Model](ctx *ctxForm.FormSubmit[T], err error, key string) error {
	var halt *form.HaltError
	if errors.As(err, &halt) {
		return err
	}
	logger.Error("A sign-in page callback failed: %v", err)
	return ctx.Halt(i18n.T(ctx, key))
}

// notify shows a toast with a title and an optional description, both
// translation keys.
func notify[T core.Model](ctx *ctxForm.FormSubmit[T], danger bool, title, description string) {
	n := notification.New(i18n.T(ctx, title))
	if danger {
		n = n.Danger()
	} else {
		n = n.Success()
	}
	if description != "" {
		n = n.Description(i18n.T(ctx, description))
	}
	n.Send(ctx)
}

// padUntil sleeps until at least d has passed since start, so an answer's
// timing doesn't show which way it went.
func padUntil(start time.Time, d time.Duration) {
	if elapsed := time.Since(start); elapsed < d {
		time.Sleep(d - elapsed)
	}
}
