package notification_test

import (
	"context"
	"testing"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/internal/apptest"
)

func withNotificationPosition(t *testing.T, position enum.NotificationPosition) {
	t.Helper()
	previous := apptest.Config()
	cfg := config.New()
	cfg.NotificationPosition = position
	apptest.SetConfig(cfg)
	t.Cleanup(func() { apptest.SetConfig(previous) })
}

// Every toast appeared top-right unless it set a position itself; an app
// couldn't move them all, for example to the centre of the bottom edge.
func TestToastsUseTheConfiguredDefaultPosition(t *testing.T) {
	cases := []struct {
		name       string
		configured enum.NotificationPosition
		build      func() *notification.Notification
		want       string
	}{
		{"no config", "", func() *notification.Notification { return notification.New("Saved") }, "top-right"},
		{"configured", notification.Bottom, func() *notification.Notification { return notification.New("Saved") }, "bottom"},
		{"an explicit position wins", notification.Bottom, func() *notification.Notification { return notification.New("Saved").TopLeft() }, "top-left"},
		{"an explicit top-right wins too", notification.Bottom, func() *notification.Notification { return notification.New("Saved").TopRight() }, "top-right"},
		{"built before the config was set", notification.BottomLeft, nil, "bottom-left"},
		{"an unknown value", enum.NotificationPosition("middle"), func() *notification.Notification { return notification.New("Saved") }, "top-right"},
	}
	early := notification.New("Made at start-up")
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			withNotificationPosition(t, c.configured)
			if c.configured == "" {
				apptest.SetConfig(nil)
			}
			n := early
			if c.build != nil {
				n = c.build()
			}
			if got := notification.GenerateNotifyCmd(context.Background(), n).Position; got != c.want {
				t.Errorf("toast position = %q, want %q", got, c.want)
			}
		})
	}
}

func TestTheConfigDefaultsToTopRight(t *testing.T) {
	if got := config.New().GetNotificationPosition(); got != enum.NotificationPositionTopRight {
		t.Errorf("new config position = %q", got)
	}
	var unset *config.IridiumConfig
	if got := unset.GetNotificationPosition(); got != enum.NotificationPositionTopRight {
		t.Errorf("nil config position = %q", got)
	}
	cfg := &config.IridiumConfig{NotificationPosition: "Bottom "}
	if got := cfg.GetNotificationPosition(); got != enum.NotificationPositionTopRight {
		t.Errorf("an unknown spelling gave %q", got)
	}
}
