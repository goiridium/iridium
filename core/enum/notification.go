package enum

// NotificationPosition is where toasts appear on screen. The notification
// package names the same values notification.TopRight and so on.
type NotificationPosition string

const (
	NotificationPositionTopLeft     NotificationPosition = "top-left"
	NotificationPositionTopRight    NotificationPosition = "top-right"
	NotificationPositionBottomLeft  NotificationPosition = "bottom-left"
	NotificationPositionBottomRight NotificationPosition = "bottom-right"
	// NotificationPositionTop is the centre of the top edge.
	NotificationPositionTop NotificationPosition = "top"
	// NotificationPositionBottom is the centre of the bottom edge.
	NotificationPositionBottom NotificationPosition = "bottom"
)

func (p NotificationPosition) String() string {
	return string(p)
}

// IsValid reports whether p is one of the positions above.
func (p NotificationPosition) IsValid() bool {
	switch p {
	case NotificationPositionTopLeft, NotificationPositionTopRight,
		NotificationPositionBottomLeft, NotificationPositionBottomRight,
		NotificationPositionTop, NotificationPositionBottom:
		return true
	default:
		return false
	}
}
