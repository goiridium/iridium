package notification

import (
	"encoding/json"
	"net/http"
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

func Notify(w http.ResponseWriter, notification *Notification) {
	jsonPayload, _ := json.Marshal(notification)
	w.Header().Set("HX-Trigger", `{"notify": `+string(jsonPayload)+`}`)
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

func (n *Notification) Send(w http.ResponseWriter) {
	Notify(w, n)
}
