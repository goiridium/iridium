package notification

// NotificationType controls the visual style of a notification (success, danger, info, warning).
type NotificationType string

const (
	Success NotificationType = "success"
	Danger  NotificationType = "danger"
	Info    NotificationType = "info"
	Warning NotificationType = "warning"
)

func (nt NotificationType) String() string {
	return string(nt)
}

// NotificationPosition determines where a notification is anchored on screen.
type NotificationPosition string

const (
	TopLeft     NotificationPosition = "top-left"
	TopRight    NotificationPosition = "top-right"
	BottomLeft  NotificationPosition = "bottom-left"
	BottomRight NotificationPosition = "bottom-right"
	Top         NotificationPosition = "top"
	Bottom      NotificationPosition = "bottom"
)

func (nt NotificationPosition) String() string {
	return string(nt)
}
