package notification_test

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/auth/user"
	"github.com/iridiumgo/iridium/core/context/ctxkeys"
	"github.com/iridiumgo/iridium/core/enum"
	notificationview "github.com/iridiumgo/iridium/view/core/notification"
)

// The toast container started at 'top-center' in the browser, so toasts the
// browser shows itself (request errors, a lost connection) ignored the app's
// default position. The container says what the default is.
func TestTheToastContainerCarriesTheDefaultPosition(t *testing.T) {
	render := func(position enum.NotificationPosition) string {
		t.Helper()
		previous := config.Config
		t.Cleanup(func() { config.Config = previous })
		cfg := config.NewIridiumConfig()
		cfg.NotificationPosition = position
		config.Config = cfg
		var output bytes.Buffer
		if err := notificationview.NotificationCentre().Render(context.Background(), &output); err != nil {
			t.Fatalf("render notification centre: %v", err)
		}
		return output.String()
	}

	if html := render(enum.NotificationPositionBottom); !strings.Contains(html, `data-default-position="bottom"`) {
		t.Error("the container doesn't carry the configured position")
	}
	if html := render(""); !strings.Contains(html, `data-default-position="top-right"`) {
		t.Error("without a configured position the container isn't top-right")
	}
}

type positionedViewUser struct{ position enum.NotificationPosition }

func (u positionedViewUser) GetID() uint                                { return 1 }
func (u positionedViewUser) GetIdentifier() string                      { return "test" }
func (u positionedViewUser) GetPasswordHash() string                    { return "" }
func (u positionedViewUser) GetByID(uint) (user.IUser, error)           { return u, nil }
func (u positionedViewUser) GetByIdentifier(string) (user.IUser, error) { return u, nil }
func (u positionedViewUser) GetNotificationPosition() enum.NotificationPosition {
	return u.position
}

// The toasts the browser shows itself went to the app's default position even
// for a user who had chosen another, so they appeared apart from that user's
// other toasts. On a signed-in page the container carries the user's position.
func TestTheToastContainerCarriesTheUsersPosition(t *testing.T) {
	previous := config.Config
	t.Cleanup(func() { config.Config = previous })
	config.Config = config.NewIridiumConfig()

	render := func(account user.IUser) string {
		t.Helper()
		ctx := context.WithValue(context.Background(), ctxkeys.User, account)
		var output bytes.Buffer
		if err := notificationview.NotificationCentre().Render(ctx, &output); err != nil {
			t.Fatalf("render notification centre: %v", err)
		}
		return output.String()
	}

	if html := render(positionedViewUser{enum.NotificationPositionBottomLeft}); !strings.Contains(html, `data-default-position="bottom-left"`) {
		t.Error("the container doesn't carry the user's position")
	}
	if html := render(positionedViewUser{"middle"}); !strings.Contains(html, `data-default-position="top-right"`) {
		t.Error("an unknown user position doesn't fall back to the app's")
	}
}
