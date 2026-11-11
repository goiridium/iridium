package defaults

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium/bootstrap"
	"github.com/goiridium/iridium/bootstrap/views"
	"github.com/goiridium/iridium/core/notification"
	notification2 "github.com/goiridium/iridium/view/core/notification"
)

func notificationViews() {
	bootstrap.RegisterNamedView[*notification.Notification](
		views.Notification, func(u *notification.Notification) (templ.Component, error) {
			return notification2.Toast(u), nil
		},
	)
}
