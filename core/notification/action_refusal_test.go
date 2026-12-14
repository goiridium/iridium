package notification

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/goiridium/iridium/core/action/actions"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxnotification"
	"github.com/goiridium/iridium/internal/apptest"
	"github.com/goiridium/iridium/network/wrapper"
)

type refusalDefinition = actions.ActionResolvable[*ctxnotification.Action[notificationActionPayload], *ctxnotification.Action[notificationActionPayload], any]

// A notification action whose button is hidden or disabled refuses its route
// with 403, as Hidden, HiddenFn, Disabled and DisabledFn promise for every
// action: a disabled button still carries the action's URL, so the page
// alone does not keep a user from posting it.
var refusalCases = []struct {
	name   string
	build  func(*refusalDefinition) *refusalDefinition
	refuse bool
}{
	{"disabled", func(d *refusalDefinition) *refusalDefinition { return d.Disabled() }, true},
	{"disabled for this payload", func(d *refusalDefinition) *refusalDefinition {
		return d.DisabledFn(func(ctx *ctxnotification.Action[notificationActionPayload]) (bool, error) {
			return ctx.Payload.ExportID == 7, nil
		})
	}, true},
	{"hidden", func(d *refusalDefinition) *refusalDefinition { return d.Hidden() }, true},
	{"hidden for this payload", func(d *refusalDefinition) *refusalDefinition {
		return d.HiddenFn(func(ctx *ctxnotification.Action[notificationActionPayload]) (bool, error) {
			return ctx.Payload.ExportID == 7, nil
		})
	}, true},
	{"enabled for this payload", func(d *refusalDefinition) *refusalDefinition {
		return d.DisabledFn(func(ctx *ctxnotification.Action[notificationActionPayload]) (bool, error) {
			return ctx.Payload.ExportID != 7, nil
		})
	}, false},
}

func TestTemporaryNotificationActionRefusesHiddenAndDisabledActions(t *testing.T) {
	configureNotificationActionSigning(t)
	resetNotificationActionRegistry(t)
	mux := http.NewServeMux()
	RegisterActionRoutes(wrapper.NewGeneralMux(mux))

	for index, tc := range refusalCases {
		t.Run(tc.name, func(t *testing.T) {
			called := false
			key := fmt.Sprintf("temporary-refusal-%d", index)
			registered := Register(tc.build(NewAction(key, func(*ctxnotification.Action[notificationActionPayload]) error {
				called = true
				return nil
			})))
			base := ctxbase.NewContext(httptest.NewRequest(http.MethodGet, "/", nil), httptest.NewRecorder())
			token, err := encodeTemporaryAction(
				&ctxnotification.Action[notificationActionPayload]{
					Context:            base,
					ToastID:            "refusal-toast",
					RecipientSessionID: "refusal-session",
				},
				Invoke(registered, notificationActionPayload{ExportID: 7}),
			)
			if err != nil {
				t.Fatalf("encode temporary action: %v", err)
			}
			request := httptest.NewRequest(http.MethodPost, notificationActionRoute(key)+"?token="+url.QueryEscape(token), nil)
			request.AddCookie(&http.Cookie{Name: apptest.Config().AnonCookieName(), Value: "refusal-session"})
			response := httptest.NewRecorder()
			mux.ServeHTTP(response, request)

			expectRefusal(t, tc.refuse, response.Code, called)
		})
	}
}

func TestPersistedNotificationActionRefusesHiddenAndDisabledActions(t *testing.T) {
	resetNotificationActionRegistry(t)
	mux := http.NewServeMux()
	RegisterActionRoutes(wrapper.NewGeneralMux(mux))

	for index, tc := range refusalCases {
		t.Run(tc.name, func(t *testing.T) {
			called := false
			key := fmt.Sprintf("persisted-refusal-%d", index)
			registered := Register(tc.build(NewAction(key, func(*ctxnotification.Action[notificationActionPayload]) error {
				called = true
				return nil
			})))
			record := &Record{
				ID:      "refusal-notification",
				UserID:  "9",
				Actions: []ActionInvocation{Invoke(registered, notificationActionPayload{ExportID: 7})},
			}
			centre := &notificationActionCentre{record: record}

			target := notificationActionRoute(key) +
				"?notification=" + url.QueryEscape(record.ID) +
				"&action=" + url.QueryEscape(record.Actions[0].ID)
			response := httptest.NewRecorder()
			mux.ServeHTTP(response, withCentre(authenticatedActionRequest(http.MethodPost, target, notificationActionUser{id: "9"}), centre))

			expectRefusal(t, tc.refuse, response.Code, called)
		})
	}
}

func expectRefusal(t *testing.T, refuse bool, code int, called bool) {
	t.Helper()
	if refuse {
		if code != http.StatusForbidden {
			t.Fatalf("expected 403, got %d", code)
		}
		if called {
			t.Fatal("the refused action ran its callback")
		}
		return
	}
	if code != http.StatusOK || !called {
		t.Fatalf("expected the action to run with 200, got %d (ran: %t)", code, called)
	}
}
