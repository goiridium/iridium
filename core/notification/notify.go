package notification

import (
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/view/utils"
)

// NotifySSE is the actual json serializable command
// that is sent over the wire to cause a notification to
// display
type NotifySSE struct {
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
	compStr, err := utils.TemplString(notification.Component())
	if err != nil {
		logger.Error("notification render failed: " + err.Error())
	}
	return NotifySSE{
		TypeStr:         notification.TypeStr,
		Position:        notification.PositionStr,
		TimeoutMs:       notification.TimeoutMsInt,
		Dismissable:     notification.DismissableBool,
		MustBeDismissed: notification.MustBeDismissedBool,
		HTML:            compStr,
		PadHTMLBool:     true,
	}
}
