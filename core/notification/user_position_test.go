package notification_test

import (
	"context"
	stdcontext "context"
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/auth/user"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/network/sse"
)

// positionedUser stores where its user wants toasts.
type positionedUser struct {
	persistedTestUser
	position enum.NotificationPosition
}

func (u positionedUser) GetNotificationPosition() enum.NotificationPosition { return u.position }

// pointerPositionedUser has a pointer receiver, so a typed nil of it panics if
// its method is called.
type pointerPositionedUser struct{ persistedTestUser }

func (u *pointerPositionedUser) GetNotificationPosition() enum.NotificationPosition {
	return enum.NotificationPositionBottomLeft
}

func TestTheDefaultPositionForAUser(t *testing.T) {
	cfg := config.New()
	cfg.NotificationPosition = notification.Bottom

	var missing *pointerPositionedUser
	for _, c := range []struct {
		name    string
		account user.IUser
		want    enum.NotificationPosition
	}{
		{"no user", nil, enum.NotificationPositionBottom},
		{"a user without a position", persistedTestUser{id: "1"}, enum.NotificationPositionBottom},
		{"a user with a position", positionedUser{persistedTestUser{id: "1"}, notification.TopLeft}, enum.NotificationPositionTopLeft},
		{"a user with no position stored", positionedUser{persistedTestUser{id: "1"}, ""}, enum.NotificationPositionBottom},
		{"a user with an unknown position", positionedUser{persistedTestUser{id: "1"}, "middle"}, enum.NotificationPositionBottom},
		{"a typed nil user", missing, enum.NotificationPositionBottom},
	} {
		if got := cfg.GetNotificationPositionFor(c.account); got != c.want {
			t.Errorf("%s: position = %q, want %q", c.name, got, c.want)
		}
	}
}

// A toast sent to a user went to the app's default position even when the
// user had chosen another, so their toasts appeared in two places: the ones
// the app positioned for them and every other one.
func TestAToastWithoutAPositionGoesWhereItsRecipientWantsIt(t *testing.T) {
	withNotificationPosition(t, notification.TopRight)
	bottomLeft := positionedUser{persistedTestUser{id: "21"}, notification.BottomLeft}

	t.Run("sent to a user", func(t *testing.T) {
		broker := sse.NewBroker()
		t.Cleanup(func() { sse.GlobalBroker = nil })

		notification.New("Alarm").SendTo(context.Background(), bottomLeft)
		if got := sentPosition(t, (<-broker.Notifier).Content); got != "bottom-left" {
			t.Errorf("position = %q, want bottom-left", got)
		}

		notification.New("Alarm").Top().SendTo(context.Background(), bottomLeft)
		if got := sentPosition(t, (<-broker.Notifier).Content); got != "top" {
			t.Errorf("an explicit position: %q, want top", got)
		}
	})

	t.Run("sent from the user's request", func(t *testing.T) {
		request := httptest.NewRequest("POST", "/", nil)
		request = request.WithContext(stdcontext.WithValue(request.Context(), ctxkeys.User, user.IUser(bottomLeft)))
		ctx := ctxbase.NewContext(request, httptest.NewRecorder())
		if got := notification.GenerateNotifyCmdWithContext(&ctx, notification.New("Saved")).Position; got != "bottom-left" {
			t.Errorf("position = %q, want bottom-left", got)
		}
	})

	if got := notification.New("Saved").GetPositionFor(context.Background(), bottomLeft); got != notification.BottomLeft {
		t.Errorf("GetPositionFor = %q, want bottom-left", got)
	}
	if got := notification.New("Saved").GetPosition(context.Background()); got != notification.TopRight {
		t.Errorf("GetPosition = %q, want the app's top-right", got)
	}
}

func TestSyncDefaultPositionTellsEachUsersPages(t *testing.T) {
	withNotificationPosition(t, notification.TopRight)
	broker := sse.NewBroker()
	t.Cleanup(func() { sse.GlobalBroker = nil })

	var missing *pointerPositionedUser
	moved := positionedUser{persistedTestUser{id: "31"}, notification.Bottom}
	notification.SyncDefaultPosition(context.Background(), moved, missing, nil, moved, persistedTestUser{id: "32"})

	want := map[string]string{"31": "bottom", "32": "top-right"}
	for range 2 {
		message := <-broker.Notifier
		var frame struct {
			Type    string
			Payload notification.DefaultPositionSSE
		}
		if err := json.Unmarshal([]byte(message.Content), &frame); err != nil {
			t.Fatalf("decode %s: %v", message.Content, err)
		}
		if frame.Type != notification.DefaultPositionEvent {
			t.Errorf("event = %q, want %q", frame.Type, notification.DefaultPositionEvent)
		}
		id := *message.TargetUserID
		if frame.Payload.Position != want[id] {
			t.Errorf("user %s: position = %q, want %q", id, frame.Payload.Position, want[id])
		}
		delete(want, id)
	}
	if len(want) != 0 {
		t.Errorf("no event for %v", want)
	}
	select {
	case message := <-broker.Notifier:
		t.Fatalf("unexpected event: %+v", message)
	default:
	}
}

func sentPosition(t *testing.T, content string) string {
	t.Helper()
	var frame struct {
		Payload notification.NotifySSE
	}
	if err := json.Unmarshal([]byte(content), &frame); err != nil {
		t.Fatalf("decode %s: %v", content, err)
	}
	return frame.Payload.Position
}
