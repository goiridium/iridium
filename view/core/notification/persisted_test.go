package notification_test

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/bootstrap/views/defaults/hooks"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	corenotification "github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/internal/registry"
	notificationview "github.com/goiridium/iridium/view/core/notification"
)

func TestPersistedListRendersEscapedContentAndActions(t *testing.T) {
	record := &corenotification.Record{
		ID:          "notification-1",
		UserID:      "1",
		Title:       `<script>alert("xss")</script>`,
		Description: "Schedule published",
		Type:        "success",
		CreatedAt:   time.Date(2026, time.July, 21, 12, 30, 0, 0, time.UTC),
	}
	var output bytes.Buffer
	err := notificationview.PersistedList("/admin/ir/notifications", []notificationview.PersistedListItem{{Record: record}}, 1).Render(context.Background(), &output)
	if err != nil {
		t.Fatalf("render persisted list: %v", err)
	}
	html := output.String()
	if strings.Contains(html, "<script>") || !strings.Contains(html, "&lt;script") {
		t.Fatalf("expected notification content to be escaped: %s", html)
	}
	for _, expected := range []string{
		"Notifications: 1",
		"hx-swap-oob=\"true\"",
		"Mark all read",
		"Clear all",
		"/notification-1/read",
		"/notification-1/delete",
		`x-data="persisted_notification_item"`,
		`@pointermove.window="trackSwipe($event)"`,
		"Mark read",
		"Delete",
	} {
		if !strings.Contains(html, expected) {
			t.Fatalf("expected rendered action %q: %s", expected, html)
		}
	}
}

// A notification's time was formatted in the server's time zone, in a fixed
// format: the same notification read differently on servers in different
// zones, and never in the viewer's. The server now writes UTC and the page
// formats it for the viewer.
func TestPersistedNotificationTimesDoNotDependOnTheServerZone(t *testing.T) {
	previous := time.Local
	t.Cleanup(func() { time.Local = previous })
	time.Local = time.FixedZone("EDT", -4*60*60)

	record := &corenotification.Record{ID: "n-1", UserID: "1", Title: "Saved", CreatedAt: time.Date(2026, time.July, 21, 12, 30, 0, 0, time.UTC).In(time.Local)}
	var output bytes.Buffer
	if err := notificationview.PersistedList("/admin/ir/notifications", []notificationview.PersistedListItem{{Record: record}}, 1).Render(context.Background(), &output); err != nil {
		t.Fatalf("render persisted list: %v", err)
	}
	html := output.String()
	for _, expected := range []string{`datetime="2026-07-21T12:30:00Z"`, "x-local-time", "2026-07-21 12:30 UTC"} {
		if !strings.Contains(html, expected) {
			t.Errorf("expected %q in %s", expected, html)
		}
	}
	if strings.Contains(html, "08:30") {
		t.Errorf("the time follows the server's zone: %s", html)
	}
}

func TestPersistedSlideOverExposesStablePublicEvents(t *testing.T) {
	hooks.RegisterHooks()
	registry.RegisterStaticView(hooks.PersistedNotificationPanelHeaderActions, templ.Raw(`<span data-hook="header-actions"></span>`))
	registry.RegisterStaticView(hooks.PersistedNotificationPanelContentBefore, templ.Raw(`<span data-hook="content-before"></span>`))
	registry.RegisterStaticView(hooks.PersistedNotificationPanelContentAfter, templ.Raw(`<span data-hook="content-after"></span>`))
	t.Cleanup(hooks.RegisterHooks)

	data := notificationview.PersistedTriggerData{BaseURL: "/admin/ir/notifications", UnreadCount: 2}
	var output bytes.Buffer
	if err := notificationview.PersistedTrigger(data).Render(context.Background(), &output); err != nil {
		t.Fatalf("render persisted trigger: %v", err)
	}
	if err := notificationview.PersistedSlideOver(data).Render(context.Background(), &output); err != nil {
		t.Fatalf("render persisted slide-over: %v", err)
	}
	html := output.String()
	for _, expected := range []string{
		"iridium:persisted-notifications-open",
		"@iridium:persisted-notifications-close.window=\"closePanel\"",
		"@keydown.window.capture.escape=\"handleEscape($event)\"",
		"Notifications",
		"ir-btn-icon-ghost",
		"/admin/ir/notifications",
		`data-hook="header-actions"`,
		`data-hook="content-before"`,
		`data-hook="content-after"`,
	} {
		if !strings.Contains(html, expected) {
			t.Fatalf("expected persisted notification markup %q: %s", expected, html)
		}
	}
	if strings.Contains(html, "x-teleport") {
		// The trigger tooltip is teleported, but the slide-over itself must not be.
		if strings.Count(html, "x-teleport") != 1 {
			t.Fatal("slide-over should remain on a stable DOM root")
		}
	}
	if strings.Contains(html, "transition-opacity") || strings.Contains(html, "ir-persisted-notifications-slide-") {
		t.Fatal("slide-over should open without transition state")
	}
}

// The unread badge and the list's count are written for the reader's language.
func TestPersistedNotificationCountsReadInTheReadersLanguage(t *testing.T) {
	for locale, want := range map[string]struct{ badge, label, list string }{
		"en": {">99+<", "Unread notifications: 1,234", "Notifications: 1,234"},
		"de": {">99+<", "Ungelesene Benachrichtigungen: 1.234", "Benachrichtigungen: 1.234"},
		"ar": {">٩٩+<", "الإشعارات غير المقروءة: ١٬٢٣٤", "الإشعارات: ١٬٢٣٤"},
	} {
		ctx := context.WithValue(context.Background(), ctxkeys.Locale, locale)
		var badge, list bytes.Buffer
		if err := notificationview.PersistedCount(1234).Render(ctx, &badge); err != nil {
			t.Fatal(err)
		}
		if err := notificationview.PersistedList("/admin/ir/notifications", nil, 1234).Render(ctx, &list); err != nil {
			t.Fatal(err)
		}
		if html := strings.Join(strings.Fields(badge.String()), " "); !strings.Contains(strings.ReplaceAll(html, " ", ""), want.badge) || !strings.Contains(html, want.label) {
			t.Errorf("%s: the badge is %s, want %s labelled %q", locale, html, want.badge, want.label)
		}
		if !strings.Contains(list.String(), want.list) {
			t.Errorf("%s: the list's count isn't %q: %s", locale, want.list, list.String())
		}
	}
}
