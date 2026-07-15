package form

import (
	"sync/atomic"

	"github.com/iridiumgo/iridium/core/notification"
)

var defaultFormSuccessNotification atomic.Pointer[notification.Notification]

// SetDefaultFormSuccessNotification configures the notification sent after a
// successful form action when the form does not override or disable it.
// Passing nil disables the application default.
func SetDefaultFormSuccessNotification(value *notification.Notification) {
	defaultFormSuccessNotification.Store(value)
}

func getDefaultFormSuccessNotification() *notification.Notification {
	return defaultFormSuccessNotification.Load()
}
