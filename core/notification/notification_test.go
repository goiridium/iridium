package notification_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/goiridium/iridium-icons/icon"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/notification"
)

func init() {
	// GenerateNotifyCmd renders the notification's templ component, which
	// requires the notification view to be registered. Production wires
	// this up via RegisterDefaultViews on app boot - tests need to do the
	// same so the renderer doesn't fall back to the "encountered an error"
	// stub.
	defaults.RegisterDefaultViews()
}

// ---------- Builder defaults ----------

func TestNew(t *testing.T) {
	t.Run("New seeds sane defaults", func(t *testing.T) {
		// New() is the public entry point.  Whatever defaults it sets are
		// what every notification will start with - getting these wrong
		// silently degrades every notification on the platform.  Pin them
		// explicitly so a refactor can't quietly re-default to e.g.
		// non-dismissable.
		n := notification.New("hello")
		if n.TitleStr != "hello" {
			t.Errorf("expected title 'hello', got %q", n.TitleStr)
		}
		if n.TypeStr != notification.Info.String() {
			t.Errorf("expected default type 'info', got %q", n.TypeStr)
		}
		if n.IconObj != icons.Lightbulb {
			t.Error("expected the default info icon")
		}
		// No position of its own: the app's default, top-right unless the
		// config sets one (see notification_position_test.go).
		if n.PositionStr != "" || n.GetPosition(context.Background()) != notification.TopRight {
			t.Errorf("expected the default position (top-right), got %q / %q", n.PositionStr, n.GetPosition(context.Background()))
		}
		if !n.DismissableBool {
			t.Errorf("expected default to be dismissable")
		}
		if n.MustBeDismissedBool {
			t.Errorf("expected MustBeDismissed default to be false")
		}
		if n.TimeoutMsInt != 5000 {
			t.Errorf("expected default timeout 5000ms, got %d", n.TimeoutMsInt)
		}
	})
}

// ---------- Type setters ----------

func TestNotificationTypes(t *testing.T) {
	cases := []struct {
		name     string
		set      func(*notification.Notification) *notification.Notification
		wantType string
		wantIcon *icon.Icon
	}{
		{"Success", func(n *notification.Notification) *notification.Notification { return n.Success() }, "success", icons.CircleCheck},
		{"Danger", func(n *notification.Notification) *notification.Notification { return n.Danger() }, "danger", icons.CircleX},
		{"Warning", func(n *notification.Notification) *notification.Notification { return n.Warning() }, "warning", icons.CircleAlert},
		{"Info", func(n *notification.Notification) *notification.Notification { return n.Info() }, "info", icons.Lightbulb},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			n := c.set(notification.New("x"))
			if n.TypeStr != c.wantType {
				t.Errorf("expected type %q, got %q", c.wantType, n.TypeStr)
			}
			if n.IconObj != c.wantIcon {
				t.Errorf("expected the default %s icon", c.wantType)
			}
		})
	}

	t.Run("explicit icon survives later type changes", func(t *testing.T) {
		n := notification.New("x").Icon(icons.Bell).Success()
		if n.IconObj != icons.Bell {
			t.Error("expected the explicitly configured icon to be preserved")
		}
	})

	t.Run("type changes replace an implicit icon", func(t *testing.T) {
		n := notification.New("x").Success().Danger()
		if n.IconObj != icons.CircleX {
			t.Error("expected danger to replace the implicit success icon")
		}
	})
}

// ---------- Position setters ----------

func TestNotificationPositions(t *testing.T) {
	cases := []struct {
		name string
		set  func(*notification.Notification) *notification.Notification
		want string
	}{
		{"TopLeft", func(n *notification.Notification) *notification.Notification { return n.TopLeft() }, "top-left"},
		{"TopRight", func(n *notification.Notification) *notification.Notification { return n.TopRight() }, "top-right"},
		{"BottomLeft", func(n *notification.Notification) *notification.Notification { return n.BottomLeft() }, "bottom-left"},
		{"BottomRight", func(n *notification.Notification) *notification.Notification { return n.BottomRight() }, "bottom-right"},
		{"Top", func(n *notification.Notification) *notification.Notification { return n.Top() }, "top"},
		{"Bottom", func(n *notification.Notification) *notification.Notification { return n.Bottom() }, "bottom"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			n := c.set(notification.New("x"))
			if n.PositionStr != c.want {
				t.Errorf("expected position %q, got %q", c.want, n.PositionStr)
			}
		})
	}
}

// ---------- Other builder methods ----------

func TestNotificationBuilders(t *testing.T) {
	t.Run("Description sets description", func(t *testing.T) {
		n := notification.New("x").Description("more info")
		if n.DescriptionStr != "more info" {
			t.Errorf("expected description 'more info', got %q", n.DescriptionStr)
		}
	})

	t.Run("Icon assigns icon pointer", func(t *testing.T) {
		n := notification.New("x").Icon(icons.Bell)
		if n.IconObj == nil {
			t.Fatal("expected icon to be set")
		}
	})

	t.Run("Timeout overrides default timeout", func(t *testing.T) {
		n := notification.New("x").Timeout(1234 * time.Millisecond)
		if n.TimeoutMsInt != 1234 {
			t.Errorf("expected timeout 1234, got %d", n.TimeoutMsInt)
		}
	})

	t.Run("Dismissible(false) flips the flag off", func(t *testing.T) {
		n := notification.New("x").Dismissible(false)
		if n.DismissableBool {
			t.Errorf("expected Dismissible(false) to clear DismissableBool")
		}
	})

	t.Run("Sticky sets the strict-dismiss flag", func(t *testing.T) {
		n := notification.New("x").Sticky()
		if !n.MustBeDismissedBool {
			t.Errorf("expected Sticky() to set MustBeDismissedBool")
		}
	})

	t.Run("Builder methods chain and survive interleaving", func(t *testing.T) {
		// Sanity: a realistic chain doesn't lose any state.
		n := notification.New("Hello").
			Description("World").
			Success().
			Icon(icons.Check).
			BottomRight().
			Timeout(2000 * time.Millisecond).
			Dismissible(false).
			Sticky()
		if n.TitleStr != "Hello" || n.DescriptionStr != "World" {
			t.Errorf("title/desc lost in chain: %+v", n)
		}
		if n.TypeStr != "success" {
			t.Errorf("type lost in chain: %q", n.TypeStr)
		}
		if n.PositionStr != "bottom-right" {
			t.Errorf("position lost in chain: %q", n.PositionStr)
		}
		if n.TimeoutMsInt != 2000 {
			t.Errorf("timeout lost in chain: %d", n.TimeoutMsInt)
		}
		if n.DismissableBool {
			t.Errorf("expected dismissable=false after chain")
		}
		if !n.MustBeDismissedBool {
			t.Errorf("expected MustBeDismissed=true after chain")
		}
	})
}

// ---------- Cmd serialization ----------

func TestGenerateNotifyCmd(t *testing.T) {
	t.Run("populates SSE payload from Notification fields", func(t *testing.T) {
		n := notification.New("Heads up").
			Description("Something happened").
			Success().
			BottomLeft().
			Timeout(3000 * time.Millisecond).
			Sticky()
		cmd := notification.GenerateNotifyCmd(context.Background(), n)
		if cmd.TypeStr != "success" {
			t.Errorf("Type: expected 'success', got %q", cmd.TypeStr)
		}
		if cmd.Position != "bottom-left" {
			t.Errorf("Position: expected 'bottom-left', got %q", cmd.Position)
		}
		if cmd.TimeoutMs != 3000 {
			t.Errorf("TimeoutMs: expected 3000, got %d", cmd.TimeoutMs)
		}
		if !cmd.MustBeDismissed {
			t.Errorf("expected MustBeDismissed=true in cmd")
		}
		if !cmd.PadHTMLBool {
			t.Errorf("expected PadHTMLBool=true (default) in cmd")
		}
		// Rendered HTML should contain the title - proves the component
		// actually executed.  We don't pin the full markup since that's
		// view-internal, but a missing title would mean rendering broke.
		if !strings.Contains(cmd.HTML, "Heads up") {
			t.Errorf("expected rendered HTML to contain title, got %q", cmd.HTML)
		}
	})

	t.Run("empty notification renders without panicking", func(t *testing.T) {
		// Defensive: GenerateNotifyCmd must never panic - Send() is
		// fire-and-forget and any panic would kill the request handler
		// that triggered the notification.
		cmd := notification.GenerateNotifyCmd(context.Background(), &notification.Notification{})
		// Empty notification still produces a valid (if unstyled) cmd.
		if cmd.HTML == "" {
			// We don't assert non-empty because the templ might choose
			// to render nothing for an empty notification - what we
			// care about is that it returned cleanly.
			t.Log("note: empty notification rendered to empty HTML; that's fine")
		}
	})
}
