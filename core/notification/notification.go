package notification

import (
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/network/sse"
)

type Notification struct {
	TitleStr       string               `json:"title"`
	DescriptionStr string               `json:"description,omitempty"`
	TypeStr        string               `json:"type"`
	IconStr        string               `json:"icon,omitempty"`
	PositionStr    string               `json:"position,omitempty"`
	ActionsArr     []notificationAction `json:"actions,omitempty"`
}

type notificationAction struct {
	Label string `json:"label"`
	URL   string `json:"url"`
}

func Notify(ctx context.CustomContext, notification *Notification) {
	sse.GlobalBroker.SendToUser(ctx.UserPtr().GetId(), "notify", notification)
}

func NewNotification(title string) *Notification {
	return &Notification{
		TitleStr: title,
		TypeStr:  "info",
	}
}

func (n *Notification) Description(description string) *Notification {
	n.DescriptionStr = description
	return n
}

func (n *Notification) Type(type_ NotificationType) *Notification {
	n.TypeStr = type_.String()
	return n
}

func (n *Notification) Icon(icon string) *Notification {
	n.IconStr = icon
	return n
}

func (n *Notification) Position(position NotificationPosition) *Notification {
	n.PositionStr = position.String()
	return n
}

func (n *Notification) Send(ctx context.CustomContext) {
	Notify(ctx, n)
}

func (n *Notification) Broadcast() {
	sse.GlobalBroker.Broadcast("notify", n)
}
