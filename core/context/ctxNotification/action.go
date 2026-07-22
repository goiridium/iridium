package ctxNotification

import "github.com/iridiumgo/iridium/core/context"

const closeNotificationPanelTrigger = "iridium:persisted-notifications-close"

// Action is the isolated request and rendering context for notification actions.
type Action[T any] struct {
	context.Context
	NotificationID     string
	ActionID           string
	ActionKey          string
	Payload            T
	Persisted          bool
	ToastID            string
	Token              string
	RecipientSessionID string
}

func (a *Action[T]) GetNotificationActionRouteValues() (string, string, string) {
	return a.NotificationID, a.ActionID, a.Token
}

// CloseNotificationPanel closes the persisted notification panel after a
// successful action response.
func (a *Action[T]) CloseNotificationPanel() {
	a.AppendHXTrigger(closeNotificationPanelTrigger, nil)
}
