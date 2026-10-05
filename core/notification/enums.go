package notification

import "github.com/iridiumgo/iridium/core/enum"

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
// It is the same type as enum.NotificationPosition, which the app's config
// uses for its default (config.IridiumConfig.NotificationPosition).
type NotificationPosition = enum.NotificationPosition

const (
	TopLeft     = enum.NotificationPositionTopLeft
	TopRight    = enum.NotificationPositionTopRight
	BottomLeft  = enum.NotificationPositionBottomLeft
	BottomRight = enum.NotificationPositionBottomRight
	// Top is the centre of the top edge.
	Top = enum.NotificationPositionTop
	// Bottom is the centre of the bottom edge.
	Bottom = enum.NotificationPositionBottom
)
