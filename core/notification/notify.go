package notification

import (
	stdctx "context"

	"github.com/goiridium/iridium/core/auth/user"
	"github.com/goiridium/iridium/core/context/ctxBase"
	"github.com/goiridium/iridium/core/logger"
	"github.com/goiridium/iridium/i18n"
	"github.com/goiridium/iridium/view/utils"
	"github.com/google/uuid"
)

// NotifySSE is the actual json serializable command
// that is sent over the wire to cause a notification to
// display
type NotifySSE struct {
	ID              string `json:"id,omitempty"`
	Position        string `json:"position"`
	TimeoutMs       int    `json:"timeoutMs"`
	Dismissable     bool   `json:"dismissable"`
	MustBeDismissed bool   `json:"mustBeDismissed"`
	TypeStr         string `json:"type"`
	PadHTMLBool     bool   `json:"padHtml"`
	HTML            string `json:"html"`
}

// GenerateNotifyCmd renders a notification without a recipient context. If
// rendering fails, the returned payload has an empty HTML body and the error is
// logged because callers dispatch notifications asynchronously.
func GenerateNotifyCmd(notification *Notification) NotifySSE {
	return generateNotifyCmd(nil, nil, notification, "")
}

// GenerateNotifyCmdWithContext resolves notification action buttons against
// the request that will receive their callbacks.
func GenerateNotifyCmdWithContext(ctx ctxBase.CustomContext, notification *Notification) NotifySSE {
	sessionID := ""
	account, _ := ctx.User()
	if account == nil {
		sessionID = ctx.AnonSession()
	}
	return generateNotifyCmd(ctx, account, notification, sessionID)
}

// generateNotifyCmd renders notification for recipient, the signed-in user it
// goes to (nil for an anonymous session): a toast without a position of its
// own takes the recipient's.
func generateNotifyCmd(ctx ctxBase.CustomContext, recipient user.IUser, notification *Notification, recipientSessionID string) NotifySSE {
	toastID := "toast-" + uuid.NewString()
	resolved := *notification
	if ctx != nil {
		resolved.ResolvedActionsArr = resolveActions(ctx, notification.ActionsArr, "", false, toastID, recipientSessionID)
	}
	var renderCtx stdctx.Context = stdctx.Background()
	if ctx != nil {
		// The request's values (locale, nonce) without its end: a toast sent
		// from work that outlives the handler rendered against a cancelled
		// context and showed the user an error instead.
		renderCtx = stdctx.WithoutCancel(ctx.GetRequest().Context())
	}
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
		Position:  notification.GetPositionFor(recipient).String(),
		TimeoutMs: notification.TimeoutMsInt,
		// A toast that stays until it is dismissed must be dismissable.
		Dismissable:     notification.DismissableBool || stays,
		MustBeDismissed: stays,
		HTML:            compStr,
		PadHTMLBool:     true,
	}
}
