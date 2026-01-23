package defaults

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/notification"
	notification2 "github.com/iridiumgo/iridium/view/core/notification"
)

func notificationViews() {
	bootstrap.RegisterNamedView[*notification.Notification](
		views.Notification, func(u *notification.Notification) (templ.Component, error) {
			return notification2.Toast(u), nil
		},
	)
}
