package notification

import (
	"encoding/json"
	"net/http"
)

type Notification struct {
	Title       string               `json:"title"`
	Description string               `json:"description,omitempty"`
	Type        string               `json:"type"`
	Icon        string               `json:"icon,omitempty"`
	Position    string               `json:"position,omitempty"`
	Actions     []notificationAction `json:"actions,omitempty"`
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
		Title: title,
		Type:  "info",
	}
}

func (n *Notification) SetDescription(description string) *Notification {
	n.Description = description
	return n
}

func (n *Notification) SetType(type_ NotificationType) *Notification {
	n.Type = type_.String()
	return n
}

func (n *Notification) SetIcon(icon string) *Notification {
	n.Icon = icon
	return n
}

func (n *Notification) SetPosition(position NotificationPosition) *Notification {
	n.Position = position.String()
	return n
}
