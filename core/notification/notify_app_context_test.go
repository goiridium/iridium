package notification_test

import (
	"context"
	"strings"
	"testing"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/network/sse"
)

// SendTo read the package-level config for a toast's default position, so a
// notification sent from background code took whichever app was built last.
// It takes the app's settings from the context it is given.
func TestSendToTakesTheAppsSettingsFromItsContext(t *testing.T) {
	broker := sse.NewBroker()
	t.Cleanup(func() { sse.GlobalBroker = nil })
	for _, position := range []notification.NotificationPosition{notification.BottomLeft, notification.Top} {
		cfg := config.New()
		cfg.NotificationPosition = position
		notification.New("Export ready").SendTo(config.NewContext(context.Background(), cfg), notifyDispatchUser{id: "21"})

		message := <-broker.Notifier
		if want := `"position":"` + position.String() + `"`; !strings.Contains(message.Content, want) {
			t.Errorf("a toast sent for an app with its toasts at %s: %s", position, message.Content)
		}
	}
}
