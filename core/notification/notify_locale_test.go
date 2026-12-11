package notification_test

import (
	"bytes"
	"context"
	stdcontext "context"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/auth/user"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/core/context/ctxnotification"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/i18n"
	"github.com/goiridium/iridium/internal/apptest"
	"github.com/goiridium/iridium/network/sse"
)

type frenchUser struct{ persistedTestUser }

func (frenchUser) GetLocale() string { return "fr" }

// A notification sent to another user (SendTo) renders in the recipient's
// language: its action labels were rendered in the app's default language.
func TestNotificationSentToAUserUsesTheirLanguage(t *testing.T) {
	previousConfig, previousBroker := apptest.Config(), sse.GlobalBroker
	t.Cleanup(func() { apptest.SetConfig(previousConfig); sse.GlobalBroker = previousBroker })
	apptest.SetConfig(config.New())
	apptest.Config().AppKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x11}, 32))
	broker := sse.NewBroker().Start()
	streams := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.URL.Query().Get("user")
		ctx := stdcontext.WithValue(r.Context(), ctxkeys.User, user.IUser(persistedTestUser{id: id}))
		broker.ServeHTTP(w, sse.WithAuthorized(r.WithContext(ctx)))
	}))
	t.Cleanup(streams.Close)
	stream := userStream(t, streams.URL, "5")

	label := notification.NewAction("locale-label", func(*ctxnotification.Action[struct{}]) error { return nil }).
		LabelFn(func(ctx *ctxnotification.Action[struct{}]) string {
			return i18n.T(ctx, "ui.notifications.dismiss")
		})
	action := notification.Register(label)
	notification.New("Rapport prêt").Actions(notification.Invoke(action)).SendTo(context.Background(), frenchUser{persistedTestUser{id: "5"}})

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
