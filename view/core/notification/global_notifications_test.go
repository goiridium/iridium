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

// Toasts appeared without being announced: the container wasn't a live
// region. It stays a list, so its items keep their list semantics.
func TestToastsAreAnnounced(t *testing.T) {
	var output bytes.Buffer
	if err := notificationview.NotificationCentre().Render(context.Background(), &output); err != nil {
		t.Fatalf("render notification centre: %v", err)
	}
	html := output.String()
	start := strings.Index(html, "<ul")
	if start < 0 {
		t.Fatalf("no toast list: %s", html)
	}
	container := html[start : start+strings.Index(html[start:], ">")]
	if !strings.Contains(container, `class="ir-toast-container"`) || !strings.Contains(container, `aria-live="polite"`) {
		t.Errorf("the toast container is not a polite live region: %s", container)
	}
	if strings.Contains(container, "role=") {
		t.Errorf("the toast container's role replaces its list role: %s", container)
	}
}
