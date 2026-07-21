package notification

import (
	"github.com/google/uuid"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/view/utils"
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

// GenerateNotifyCmd renders the notification's templ component and returns a
// NotifySSE payload ready to be broadcast over the SSE channel. If the component
// fails to render the returned payload will have an empty HTML body and the
// error will be logged rather than propagated, since callers dispatch fire-and-forget.
func GenerateNotifyCmd(notification *Notification) NotifySSE {
	return generateNotifyCmd(nil, notification, "")
}

// GenerateNotifyCmdWithContext resolves notification action buttons against
// the request that will receive their callbacks.
func GenerateNotifyCmdWithContext(ctx context.CustomContext, notification *Notification) NotifySSE {
	sessionID := ""
	if ctx.UserPtr() == nil {
		sessionID = ctx.GetAnonSession()
	}
	return generateNotifyCmd(ctx, notification, sessionID)
}

func generateNotifyCmd(ctx context.CustomContext, notification *Notification, recipientSessionID string) NotifySSE {
	toastID := "toast-" + uuid.NewString()
	resolved := *notification
	if ctx != nil {
		resolved.ResolvedActionsArr = resolveActions(ctx, notification.ActionsArr, "", false, toastID, recipientSessionID)
	}
	compStr, err := utils.TemplString(resolved.Component())
	if err != nil {
		logger.Error("notification render failed: " + err.Error())
	}
	return NotifySSE{
		ID:              toastID,
		TypeStr:         notification.TypeStr,
		Position:        notification.PositionStr,
		TimeoutMs:       notification.TimeoutMsInt,
		Dismissable:     notification.DismissableBool,
		MustBeDismissed: notification.MustBeDismissedBool,
		HTML:            compStr,
		PadHTMLBool:     true,
	}
}
