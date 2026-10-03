package notification_test

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/config"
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
