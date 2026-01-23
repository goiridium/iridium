package notification

// NotifySSE is the actual json serializable command
// that is sent over the wire to cause a notification to
// display
type NotifySSE struct {
	Position        string
	TimeoutMs       int
	Dismissable     bool
	MustBeDismissed bool
	HTML            string
}

func GenerateNotifyCmd(notification *Notification) NotifySSE {
	return NotifySSE{
		Position: notification.PositionStr,
	}
}
