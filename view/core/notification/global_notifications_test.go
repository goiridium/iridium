package notification_test

import (
	"bytes"
	"context"
	"strings"
	"testing"

	notificationview "github.com/iridiumgo/iridium/view/core/notification"
)

func TestNotificationDescriptionsRenderAtTheirFinalHeight(t *testing.T) {
	var output bytes.Buffer
	if err := notificationview.NotificationCentre().Render(context.Background(), &output); err != nil {
		t.Fatalf("render notification centre: %v", err)
	}

	html := output.String()
	if !strings.Contains(html, `x-show="toast.description"`) {
		t.Fatal("notification descriptions should remain conditional")
	}
	if strings.Contains(html, "x-collapse") {
		t.Fatal("notification descriptions must not animate their height during stack positioning")
	}
}
