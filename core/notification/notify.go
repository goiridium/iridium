package notification

import "github.com/iridiumgo/iridium/view/utils"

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

func GenerateNotifyCmd(notification *Notification) NotifySSE {
	compStr, _ := utils.TemplString(notification.Component())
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
