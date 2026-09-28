package notification_test

import (
	"bytes"
	stdcontext "context"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/auth/user"
	"github.com/iridiumgo/iridium/core/context/ctxNotification"
	"github.com/iridiumgo/iridium/core/context/ctxkeys"
	"github.com/iridiumgo/iridium/core/notification"
	"github.com/iridiumgo/iridium/i18n"
	"github.com/iridiumgo/iridium/network/sse"
)

type frenchUser struct{ persistedTestUser }

func (frenchUser) GetLocale() string { return "fr" }

// A notification sent to another user (SendTo) renders in the recipient's
// language: its action labels were rendered in the app's default language.
func TestNotificationSentToAUserUsesTheirLanguage(t *testing.T) {
	previousConfig, previousBroker := config.Config, sse.GlobalBroker
	t.Cleanup(func() { config.Config, sse.GlobalBroker = previousConfig, previousBroker })
	config.Config = config.NewIridiumConfig()
	config.Config.AppKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x11}, 32))
	broker := sse.NewBroker().Start()
	streams := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.Atoi(r.URL.Query().Get("user"))
		ctx := stdcontext.WithValue(r.Context(), ctxkeys.User, user.IUser(persistedTestUser{id: uint(id)}))
		broker.ServeHTTP(w, sse.WithAuthorized(r.WithContext(ctx)))
	}))
	t.Cleanup(streams.Close)
	stream := userStream(t, streams.URL, 5)

	label := notification.NewAction("locale-label", func(*ctxNotification.Action[struct{}]) error { return nil }).
		LabelFn(func(ctx *ctxNotification.Action[struct{}]) string {
			return i18n.T(ctx, "ui.notifications.dismiss")
		})
	action := notification.Register(label)
	notification.New("Rapport prêt").Actions(notification.Invoke(action)).SendTo(frenchUser{persistedTestUser{id: 5}})

	want := i18n.T(stdcontext.WithValue(stdcontext.Background(), ctxkeys.Locale, "fr"), "ui.notifications.dismiss")
	select {
	case line := <-stream:
		if !strings.Contains(line, want) {
			t.Fatalf("the toast is not in the recipient's language (want %q): %s", want, line)
		}
	case <-time.After(time.Second):
		t.Fatal("the recipient did not receive the notification")
	}
}
