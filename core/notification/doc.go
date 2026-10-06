// Package notification builds and sends toasts, and stores notifications for
// the notification centre.
//
// Collapsed stacks show the front toast and narrow edges of the cards behind
// it. Hovering the stack reveals each full card and pauses dismissal timers.
//
// A toast appears where its Position (or TopLeft, Bottom, ...) puts it. One
// without a position of its own appears at the app's default: the config's
// NotificationPosition, top-right unless set. The default also places the
// toasts the browser shows itself (a refused request, a lost connection, a
// copied value). For example, to show toasts at the centre of the bottom
// edge unless a toast says otherwise:
//
//	cfg := config.NewIridiumConfig()
//	cfg.NotificationPosition = notification.Bottom
package notification
