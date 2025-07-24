package notification

import (
	"encoding/json"
	"net/http"
)

type Notification struct {
	Title       string               `json:"title"`
	Description string               `json:"description,omitempty"`
	Type        string               `json:"type"` // success, error, info, warning
	Icon        string               `json:"icon,omitempty"`
	Position    string               `json:"position,omitempty"`
	Actions     []NotificationAction `json:"actions,omitempty"`
}

type NotificationAction struct {
	Label string `json:"label"`
	URL   string `json:"url"`
}

func Notify(w http.ResponseWriter, notification Notification) {
	jsonPayload, _ := json.Marshal(notification)
	w.Header().Set("HX-Trigger", `{"notify": `+string(jsonPayload)+`}`)
}
