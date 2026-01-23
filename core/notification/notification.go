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
	// 1. Try to send to Authenticated User
	user := ctx.UserPtr()
	if user != nil && user.GetId() != 0 {
		sse.GlobalBroker.SendToUser(user.GetId(), "notify", notification)
		return
	}

	// 2. Fallback: Send to Anonymous Session
	// This uses the helper we made in Step 1 to get the cookie value
	sessionID := ctx.GetOrSetSessionID()
	sse.GlobalBroker.SendToSession(sessionID, "notify", notification)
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

func (n *Notification) Success() *Notification {
	return n.Type(Success)
}

func (n *Notification) Danger() *Notification {
	return n.Type(Danger)
}

func (n *Notification) Warning() *Notification {
	return n.Type(Warning)
}

func (n *Notification) Info() *Notification {
	return n.Type(Info)
}

func (n *Notification) Type(type_ NotificationType) *Notification {
	n.TypeStr = type_.String()
	return n
}

func (n *Notification) Icon(icon string) *Notification {
	n.IconStr = icon
	return n
}

func (n *Notification) TopLeft() *Notification {
	return n.Position(TopLeft)
}
func (n *Notification) TopRight() *Notification {
	return n.Position(TopRight)
}
func (n *Notification) BottomLeft() *Notification {
	return n.Position(BottomLeft)
}
func (n *Notification) BottomRight() *Notification {
	return n.Position(BottomRight)
}
func (n *Notification) Top() *Notification {
	return n.Position(Top)
}
func (n *Notification) Bottom() *Notification {
	return n.Position(Bottom)
}

func (n *Notification) Position(position NotificationPosition) *Notification {
	n.PositionStr = position.String()
	return n
}

func (n *Notification) Send(ctx context.CustomContext) {
	Notify(ctx, n)
}
