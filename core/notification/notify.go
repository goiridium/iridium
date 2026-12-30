package notification

import (
	stdctx "context"
	"uuid"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/auth/user"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/core/logger"
	"github.com/goiridium/iridium/core/security/csp"
	"github.com/goiridium/iridium/i18n"
	"github.com/goiridium/iridium/view/utils"
)

// NotifySSE is the actual json serializable command
// that is sent over the wire to cause a notification to
// display. Send it through the app's broker: the browser shows HTML only from
// the event stream and from the end of a response (InResponse), not from a
// notify event or an HX-Trigger header.
type NotifySSE struct {
	ID              string `json:"id,omitempty"`
	Position        string `json:"position"`
	TimeoutMs       int    `json:"timeoutMs"`
	Dismissable     bool   `json:"dismissable"`
	MustBeDismissed bool   `json:"mustBeDismissed"`
	TypeStr         string `json:"type"`
	PadHTMLBool     bool   `json:"padHtml"`
	// HTML is shown as it is, like any markup the server renders, so text in
	// it must be escaped (templ does).
	HTML string `json:"html"`
	// Nonce is set in CSPMode: the hx-nonce the htmx elements in HTML carry.
	// The browser replaces it with its page's nonce, and htmx ignores every
	// element that doesn't carry it, so markup injected into HTML can't send
	// requests.
	Nonce string `json:"nonce,omitempty"`
}

// GenerateNotifyCmd renders a notification without a recipient, in ctx (the
// app's settings come from it). If rendering fails, the returned payload has
// an empty HTML body and the error is logged because callers dispatch
// notifications asynchronously.
func GenerateNotifyCmd(ctx stdctx.Context, notification *Notification) NotifySSE {
	return generateNotifyCmd(ctx, nil, nil, notification, "")
}

// GenerateNotifyCmdWithContext resolves notification action buttons against
// the request that will receive their callbacks.
func GenerateNotifyCmdWithContext(ctx ctxbase.CustomContext, notification *Notification) NotifySSE {
	sessionID := ""
	account, _ := ctx.User()
	if account == nil {
		sessionID = ctx.AnonSession()
	}
	return generateNotifyCmd(nil, ctx, account, notification, sessionID)
}

// generateNotifyCmd renders notification for recipient, the signed-in user it
// goes to (nil for an anonymous session): a toast without a position of its
// own takes the recipient's. It renders in ctx's request, or in app when there
// is no ctx.
func generateNotifyCmd(app stdctx.Context, ctx ctxbase.CustomContext, recipient user.IUser, notification *Notification, recipientSessionID string) NotifySSE {
	toastID := "toast-" + uuid.New().String()
	resolved := *notification
	if ctx != nil {
		resolved.ResolvedActionsArr = resolveActions(ctx, notification.ActionsArr, "", false, toastID, recipientSessionID)
	}
	renderCtx := app
	if ctx != nil {
		renderCtx = ctx.GetRequest().Context()
	}
	if renderCtx == nil {
		renderCtx = stdctx.Background()
	}
	// The request's values (locale, nonce) without its end: a toast sent from
	// work that outlives the handler rendered against a cancelled context and
	// showed the user an error instead.
	renderCtx, nonce := withToastNonce(stdctx.WithoutCancel(renderCtx))
	compStr, err := utils.TemplStringCtx(renderCtx, resolved.Component())
	if err != nil {
		logger.Error("notification render failed: " + err.Error())
		compStr = `<div class="notification-error">` + i18n.T(renderCtx, "errors.internal") + `</div>`
	}
	// A toast without a timeout stays until it is dismissed; the client would
	// otherwise show it for its default 5 seconds.
	stays := notification.MustBeDismissedBool || notification.TimeoutMsInt <= 0
	return NotifySSE{
		ID:        toastID,
		TypeStr:   notification.TypeStr,
		Position:  notification.GetPositionFor(renderCtx, recipient).String(),
		TimeoutMs: notification.TimeoutMsInt,
		// A toast that stays until it is dismissed must be dismissable.
		Dismissable:     notification.DismissableBool || stays,
		MustBeDismissed: stays,
		HTML:            compStr,
		Nonce:           nonce,
		PadHTMLBool:     true,
	}
}

// withToastNonce gives a toast rendered in CSPMode a nonce of its own, in
// place of the sender's request's: the page that shows the toast was rendered
// by another request, and a recipient's toast by none. Without a nonce (its
// random source failed) the toast shows, but its buttons do nothing.
func withToastNonce(ctx stdctx.Context) (stdctx.Context, string) {
	if !config.From(ctx).CSPMode {
		return ctx, ""
	}
	nonce, err := csp.NewNonce()
	if err != nil {
		logger.Error("notification nonce failed: " + err.Error())
	}
	return stdctx.WithValue(ctx, ctxkeys.NonceKey, nonce), nonce
}
