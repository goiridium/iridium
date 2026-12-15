package form

import (
	"context"

	"github.com/goiridium/iridium/core/notification"
)

type successNotificationKey struct{}

// NewSuccessNotificationContext returns ctx carrying n, the notification the
// forms of the app ctx belongs to send after a successful action when they
// set none of their own (nil: none). An app's requests carry its own
// (DefaultFormSuccessNotification).
func NewSuccessNotificationContext(ctx context.Context, n *notification.Notification) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, successNotificationKey{}, n)
}

// defaultSuccessNotification is the notification the forms of the app ctx
// belongs to send after a successful action, or nil.
func defaultSuccessNotification(ctx context.Context) *notification.Notification {
	n, _ := ctx.Value(successNotificationKey{}).(*notification.Notification)
	return n
}
