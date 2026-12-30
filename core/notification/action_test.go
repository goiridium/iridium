package notification

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/goiridium/iridium/bootstrap/auth"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/internal/apptest"

	"github.com/PuerkitoBio/goquery"
	"github.com/goiridium/iridium/core/auth/user"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/core/context/ctxnotification"
	"github.com/goiridium/iridium/network/routes"
	"github.com/goiridium/iridium/network/sse"
	"github.com/goiridium/iridium/network/wrapper"
)

type notificationActionPayload struct {
	ExportID uint `json:"exportId"`
}

type notificationActionUser struct{ id string }

type notificationActionCentre struct {
	record *Record
}

func (c *notificationActionCentre) Persist(_ context.Context, value *Notification, recipient user.IUser) error {
	return nil
}
func (c *notificationActionCentre) PersistAll(_ context.Context, value *Notification, recipients ...user.IUser) error {
	return nil
}
func (c *notificationActionCentre) List(_ context.Context, userID string, limit int) ([]PersistedModel, error) {
	if c.record.UserID == userID {
		return []PersistedModel{c.record}, nil
	}
	return nil, nil
}
func (c *notificationActionCentre) Count(_ context.Context, userID string) (int64, error) {
	return 1, nil
}
func (c *notificationActionCentre) UnreadCount(_ context.Context, userID string) (int64, error) {
	return 1, nil
}
func (c *notificationActionCentre) MarkRead(_ context.Context, userID string, id string) error {
	return nil
}
func (c *notificationActionCentre) MarkAllRead(_ context.Context, userID string) error { return nil }
func (c *notificationActionCentre) Delete(_ context.Context, userID string, id string) error {
	return nil
}
func (c *notificationActionCentre) DeleteAll(_ context.Context, userID string) error { return nil }
func (c *notificationActionCentre) Get(_ context.Context, userID string, id string) (PersistedModel, error) {
	if c.record.UserID != userID || c.record.ID != id {
		return nil, ErrPersistedNotificationNotFound
	}
	return c.record, nil
}

func (u notificationActionUser) GetID() string { return u.id }

func TestNotificationActionsResolveAndExecuteForTemporaryAndPersistedNotifications(t *testing.T) {
	previousAppKey := apptest.Config().AppKey
	apptest.Config().AppKey = base64.StdEncoding.EncodeToString([]byte("01234567890123456789012345678901"))

	notificationActions.Lock()
	notificationActions.values = make(map[string]registeredAction)
	notificationActions.Unlock()
	t.Cleanup(func() {
		apptest.Config().AppKey = previousAppKey
		notificationActions.Lock()
		notificationActions.values = make(map[string]registeredAction)
		notificationActions.Unlock()
	})

	called := make(chan *ctxnotification.Action[notificationActionPayload], 2)
	registered := Register(
		NewAction("retry-export", func(ctx *ctxnotification.Action[notificationActionPayload]) error {
			if ctx.Persisted {
				ctx.CloseNotificationPanel()
				ctx.RedirectRaw("/exports")
			}
			called <- ctx
			return nil
		}).
			Authorize(auth.AllowWhen(func(ctx *ctxnotification.Action[notificationActionPayload]) bool {
				return ctx.Payload.ExportID != 99
			})).
			LabelFn(func(ctx *ctxnotification.Action[notificationActionPayload]) (string, error) {
				return "Retry export " + strconv.FormatUint(uint64(ctx.Payload.ExportID), 10), nil
			}).
			Secondary().
			Attributes(map[string]any{"data-notification-action": "retry"}),
	)
	targeted := Register(
		NewAction("targeted-action", func(*ctxnotification.Action[notificationActionPayload]) error {
			return nil
		}).
			HiddenFn(func(ctx *ctxnotification.Action[notificationActionPayload]) (bool, error) {
				account, _ := ctx.User()
				return account == nil || account.GetID() != "9", nil
			}).
			Label("View").
			Link().
			Attributes(map[string]any{"data-notification-action": "retry"}),
	)

	mux := http.NewServeMux()
	RegisterActionRoutes(wrapper.NewGeneralMux(mux))

	t.Run("recipient-targeted action", func(t *testing.T) {
		broker := sse.NewBroker()
		recipient := notificationActionUser{id: "9"}
		New("Export ready").Actions(Invoke(targeted, notificationActionPayload{ExportID: 12})).SendTo(sse.NewContext(context.Background(), broker), recipient)

		message := <-broker.Notifier
		if message.TargetUserID == nil || *message.TargetUserID != recipient.id {
			t.Fatalf("expected notification to target user %q: %+v", recipient.id, message)
		}
		var envelope sse.StreamMessage
		if err := json.Unmarshal([]byte(message.Content), &envelope); err != nil {
			t.Fatalf("decode SSE notification: %v", err)
		}
		payload, err := json.Marshal(envelope.Payload)
		if err != nil {
			t.Fatalf("encode SSE notification payload: %v", err)
		}
		var command NotifySSE
		if err := json.Unmarshal(payload, &command); err != nil {
			t.Fatalf("decode notification command: %v", err)
		}
		postPath := actionPostPath(t, command.HTML)
		parsedPath, err := url.Parse(postPath)
		if err != nil {
			t.Fatalf("parse targeted action path: %v", err)
		}
		claims, err := decodeTemporaryAction(config.From(nil), parsedPath.Query().Get("token"))
		if err != nil {
			t.Fatalf("decode targeted action: %v", err)
		}
		if claims.UserID != recipient.id {
			t.Fatalf("expected action token for user %q, got %q", recipient.id, claims.UserID)
		}
	})

	t.Run("temporary action", func(t *testing.T) {
		request := httptest.NewRequest(http.MethodGet, "/", nil)
		request.AddCookie(&http.Cookie{Name: apptest.Config().AnonCookieName(), Value: "temporary-session"})
		ctx := ctxbase.NewContext(request, httptest.NewRecorder())
		validFor := 15 * time.Minute
		issuedAt := time.Now()
		cmd := GenerateNotifyCmdWithContext(
			&ctx,
			New("Export failed").Actions(Invoke(registered, notificationActionPayload{ExportID: 7}).ValidFor(validFor)),
		)
		postPath := actionPostPath(t, cmd.HTML)
		if !strings.Contains(cmd.HTML, "Retry export 7") {
			t.Fatalf("temporary action did not resolve against its payload: %s", cmd.HTML)
		}
		parsedPath, err := url.Parse(postPath)
		if err != nil {
			t.Fatalf("parse temporary action path: %v", err)
		}
		claims, err := decodeTemporaryAction(config.From(nil), parsedPath.Query().Get("token"))
		if err != nil {
			t.Fatalf("decode temporary action: %v", err)
		}
		expiresIn := time.UnixMilli(claims.ExpiresAt).Sub(issuedAt)
		if expiresIn < validFor-time.Second || expiresIn > validFor+time.Second {
			t.Fatalf("expected temporary action lifetime near %s, got %s", validFor, expiresIn)
		}

		postRequest := httptest.NewRequest(http.MethodPost, postPath, nil)
		postRequest.AddCookie(&http.Cookie{Name: apptest.Config().AnonCookieName(), Value: "temporary-session"})
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, postRequest)
		if response.Code != http.StatusOK {
			t.Fatalf("expected temporary action response 200, got %d: %s", response.Code, response.Body.String())
		}
		invoked := <-called
		if invoked.Payload.ExportID != 7 || invoked.Persisted || invoked.ToastID != cmd.ID {
			t.Fatalf("unexpected temporary action context: %+v", invoked)
		}
		if !strings.Contains(response.Header().Get("HX-Trigger"), "toast-burn") {
			t.Fatal("expected a successful temporary action to dismiss its toast")
		}
	})

	t.Run("persisted action", func(t *testing.T) {
		recipient := notificationActionUser{id: "9"}
		record := &Record{
			ID:      "persisted-notification",
			UserID:  recipient.id,
			Title:   "Export failed",
			Type:    "danger",
			Actions: []ActionInvocation{Invoke(registered, notificationActionPayload{ExportID: 8})},
		}
		centre := &notificationActionCentre{record: record}

		request := authenticatedActionRequest(http.MethodGet, "/", recipient)
		ctx := ctxbase.NewContext(request, httptest.NewRecorder())
		resolved := ResolvePersistedActions(&ctx, record)
		if len(resolved) != 1 {
			t.Fatalf("expected one resolved persisted action, got %d", len(resolved))
		}
		postPath, ok := resolved[0].GetButtonBlock().GetAttributes()["hx-post"].(string)
		if !ok || postPath == "" {
			t.Fatalf("persisted action did not receive an hx-post route: %+v", resolved[0].GetButtonBlock().GetAttributes())
		}

		postRequest := withCentre(authenticatedActionRequest(http.MethodPost, postPath, recipient), centre)
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, postRequest)
		if response.Code != http.StatusOK {
			t.Fatalf("expected persisted action response 200, got %d: %s", response.Code, response.Body.String())
		}
		invoked := <-called
		if invoked.Payload.ExportID != 8 || !invoked.Persisted || invoked.NotificationID != record.ID {
			t.Fatalf("unexpected persisted action context: %+v", invoked)
		}
		if !strings.Contains(response.Header().Get("HX-Trigger"), "persisted-notifications-changed") {
			t.Fatal("expected a successful persisted action to refresh the notification centre")
		}
		if !strings.Contains(response.Header().Get("HX-Trigger"), "iridium:persisted-notifications-close") {
			t.Fatal("expected the action context to close the persisted notification panel")
		}
		if !strings.Contains(response.Header().Get("HX-Location"), `"path":"/exports"`) {
			t.Fatal("expected the panel close trigger to compose with an HTMX redirect")
		}
	})

	t.Run("authorization", func(t *testing.T) {
		request := httptest.NewRequest(http.MethodGet, "/", nil)
		request.AddCookie(&http.Cookie{Name: apptest.Config().AnonCookieName(), Value: "temporary-session"})
		ctx := ctxbase.NewContext(request, httptest.NewRecorder())
		cmd := GenerateNotifyCmdWithContext(
			&ctx,
			New("Export failed").Actions(Invoke(registered, notificationActionPayload{ExportID: 99})),
		)

		postRequest := httptest.NewRequest(http.MethodPost, actionPostPath(t, cmd.HTML), nil)
		postRequest.AddCookie(&http.Cookie{Name: apptest.Config().AnonCookieName(), Value: "temporary-session"})
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, postRequest)
		if response.Code != http.StatusForbidden {
			t.Fatalf("expected unauthorized notification action response 403, got %d", response.Code)
		}
		if response.Header().Get("HX-Trigger") != "" {
			t.Fatalf("unauthorized notification action emitted success triggers: %s", response.Header().Get("HX-Trigger"))
		}
		select {
		case invoked := <-called:
			t.Fatalf("unauthorized notification action invoked its callback: %+v", invoked)
		default:
		}
	})
}

func TestActionInvocationValidForRejectsNonPositiveDuration(t *testing.T) {
	for _, duration := range []time.Duration{0, -time.Second} {
		t.Run(duration.String(), func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatal("expected non-positive action lifetime to panic")
				}
			}()
			ActionInvocation{}.ValidFor(duration)
		})
	}
}

func TestNotificationActionDispatcherLooksUpActionsAtRequestTime(t *testing.T) {
	configureNotificationActionSigning(t)
	resetNotificationActionRegistry(t)

	mux := http.NewServeMux()
	RegisterActionRoutes(wrapper.NewGeneralMux(mux))

	called := false
	registered := Register(NewAction("registered-later", func(*ctxnotification.Action[notificationActionPayload]) error {
		called = true
		return nil
	}).Attributes(map[string]any{"data-notification-action": "retry"}))
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.AddCookie(&http.Cookie{Name: apptest.Config().AnonCookieName(), Value: "late-registration-session"})
	ctx := ctxbase.NewContext(request, httptest.NewRecorder())
	command := GenerateNotifyCmdWithContext(
		&ctx,
		New("Ready").Actions(Invoke(registered, notificationActionPayload{ExportID: 7})),
	)

	postRequest := httptest.NewRequest(http.MethodPost, actionPostPath(t, command.HTML), nil)
	postRequest.AddCookie(&http.Cookie{Name: apptest.Config().AnonCookieName(), Value: "late-registration-session"})
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, postRequest)

	if response.Code != http.StatusOK {
		t.Fatalf("expected dispatcher to resolve an action registered after its route, got %d", response.Code)
	}
	if !called {
		t.Fatal("expected the dynamically resolved notification action to run")
	}
}

func TestNotificationActionRouteDoesNotConflictWithPersistedNotificationRoutes(t *testing.T) {
	mux := http.NewServeMux()
	base := routes.PersistedNotificationsRoute
	noop := func(http.ResponseWriter, *http.Request) {}
	mux.HandleFunc("GET "+base, noop)
	mux.HandleFunc("GET "+base+"/count", noop)
	mux.HandleFunc("POST "+base+"/{id}/read", noop)
	mux.HandleFunc("POST "+base+"/read-all", noop)
	mux.HandleFunc("POST "+base+"/{id}/delete", noop)
	mux.HandleFunc("POST "+base+"/delete-all", noop)

	RegisterActionRoutes(wrapper.NewGeneralMux(mux))
}

func TestTemporaryNotificationActionDefersOnlyMissingPanelPaths(t *testing.T) {
	configureNotificationActionSigning(t)
	resetNotificationActionRegistry(t)
	registered := Register(NewAction("panel-path", func(*ctxnotification.Action[notificationActionPayload]) error { return nil }))
	recipient := notificationActionUser{id: "9"}

	withoutPanelRequest := authenticatedActionRequest(http.MethodGet, "/", recipient)
	withoutPanel := ctxbase.NewContext(withoutPanelRequest, httptest.NewRecorder())
	withoutPanelCommand := GenerateNotifyCmdWithContext(
		&withoutPanel,
		New("Ready").Actions(Invoke(registered, notificationActionPayload{})),
	)
	withoutPanelDocument, err := goquery.NewDocumentFromReader(strings.NewReader(withoutPanelCommand.HTML))
	if err != nil {
		t.Fatalf("parse panel-neutral notification: %v", err)
	}
	withoutPanelAction := withoutPanelDocument.Find("[data-ir-panel-relative-action]")
	if withoutPanelAction.Length() != 1 {
		t.Fatalf("expected a panel-neutral temporary action marker: %s", withoutPanelCommand.HTML)
	}

	withPanelRequest := authenticatedActionRequest(http.MethodGet, "/admin/logs", recipient)
	withPanelRequest = withPanelRequest.WithContext(context.WithValue(withPanelRequest.Context(), ctxkeys.PanelPath, "/admin"))
	withPanel := ctxbase.NewContext(withPanelRequest, httptest.NewRecorder())
	withPanelCommand := GenerateNotifyCmdWithContext(
		&withPanel,
		New("Ready").Actions(Invoke(registered, notificationActionPayload{})),
	)
	withPanelDocument, err := goquery.NewDocumentFromReader(strings.NewReader(withPanelCommand.HTML))
	if err != nil {
		t.Fatalf("parse panel-bound notification: %v", err)
	}
	withPanelAction := withPanelDocument.Find("button[hx-post]")
	postPath, ok := withPanelAction.Attr("hx-post")
	if !ok || !strings.HasPrefix(postPath, "/admin/ir/notifications/actions/panel-path/invoke?") {
		t.Fatalf("expected a server-bound panel action path, got %q", postPath)
	}
	if withPanelDocument.Find("[data-ir-panel-relative-action]").Length() != 0 {
		t.Fatal("expected a server-bound action to omit the panel-relative marker")
	}
}

// The confirmation of a notification's action names it, as any action's does.
func TestANotificationActionsConfirmationNamesIt(t *testing.T) {
	configureNotificationActionSigning(t)
	resetNotificationActionRegistry(t)
	undo := func(*ctxnotification.Action[notificationActionPayload]) error { return nil }
	recipient := notificationActionUser{id: "9"}
	ctx := ctxbase.NewContext(authenticatedActionRequest(http.MethodGet, "/", recipient), httptest.NewRecorder())
	command := GenerateNotifyCmdWithContext(&ctx, New("Archived").Actions(
		Invoke(Register(NewAction("undo", undo).Label("Undo").RequiresConfirmation()), notificationActionPayload{}),
	))
	document, err := goquery.NewDocumentFromReader(strings.NewReader(command.HTML))
	if err != nil {
		t.Fatal(err)
	}
	button := document.Find("button[hx-post]")
	if title, confirm := button.AttrOr("hx-confirm-title", ""), button.AttrOr("hx-confirm-button", ""); title != "Undo?" || confirm != "Undo" {
		t.Errorf("the dialog asks %q with a %q button, want Undo? and Undo", title, confirm)
	}
}

func TestTemporaryNotificationActionRejectsExpiredAndTamperedTokens(t *testing.T) {
	configureNotificationActionSigning(t)

	expired := signedTemporaryActionClaims(t, temporaryActionClaims{
		Key:       "retry-export",
		ActionID:  "expired-action",
		Payload:   json.RawMessage(`{"exportId":7}`),
		Session:   sessionDigest("temporary-session"),
		ToastID:   "expired-toast",
		ExpiresAt: time.Now().Add(-time.Millisecond).UnixMilli(),
	})
	if _, err := decodeTemporaryAction(config.From(nil), expired); !errors.Is(err, ErrNotificationActionInvalid) {
		t.Fatalf("expected expired action to be invalid, got %v", err)
	}

	claims := temporaryActionClaims{
		Key:       "retry-export",
		ActionID:  "tampered-action",
		Payload:   json.RawMessage(`{"exportId":7}`),
		Session:   sessionDigest("temporary-session"),
		ToastID:   "tampered-toast",
		ExpiresAt: time.Now().Add(time.Hour).UnixMilli(),
	}
	valid := signedTemporaryActionClaims(t, claims)
	_, signature, ok := strings.Cut(valid, ".")
	if !ok {
		t.Fatal("expected signed temporary action token")
	}
	claims.Payload = json.RawMessage(`{"exportId":999}`)
	tamperedData, err := json.Marshal(claims)
	if err != nil {
		t.Fatalf("encode tampered claims: %v", err)
	}
	tampered := base64.RawURLEncoding.EncodeToString(tamperedData) + "." + signature
	if _, err := decodeTemporaryAction(config.From(nil), tampered); !errors.Is(err, ErrNotificationActionInvalid) {
		t.Fatalf("expected tampered payload to be invalid, got %v", err)
	}
}

func TestTemporaryNotificationActionRejectsMalformedTokens(t *testing.T) {
	configureNotificationActionSigning(t)
	validClaims := temporaryActionClaims{
		Key:       "retry-export",
		ActionID:  "valid-action",
		Payload:   json.RawMessage(`{"exportId":7}`),
		Session:   sessionDigest("temporary-session"),
		ToastID:   "valid-toast",
		ExpiresAt: time.Now().Add(time.Hour).UnixMilli(),
	}
	valid := signedTemporaryActionClaims(t, validClaims)
	payloadPart, signaturePart, ok := strings.Cut(valid, ".")
	if !ok {
		t.Fatal("expected signed temporary action token")
	}
	signature, err := base64.RawURLEncoding.DecodeString(signaturePart)
	if err != nil {
		t.Fatalf("decode valid signature: %v", err)
	}

	cases := map[string]string{
		"empty":                "",
		"missing separator":    "token",
		"missing payload":      ".signature",
		"missing signature":    payloadPart + ".",
		"invalid payload data": "%%%." + signaturePart,
		"invalid signature":    payloadPart + ".%%%",
		"truncated signature":  payloadPart + "." + base64.RawURLEncoding.EncodeToString(signature[:len(signature)-1]),
		"malformed claims":     signedTemporaryActionData(t, []byte(`{"key":`)),
	}
	for name, token := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := decodeTemporaryAction(config.From(nil), token); !errors.Is(err, ErrNotificationActionInvalid) {
				t.Fatalf("expected malformed token to be invalid, got %v", err)
			}
		})
	}
}

func TestTemporaryNotificationActionRejectsDifferentRecipient(t *testing.T) {
	configureNotificationActionSigning(t)
	invocation := ActionInvocation{
		ID:      "recipient-action",
		Key:     "retry-export",
		Payload: json.RawMessage(`{"exportId":7}`),
	}

	owner := notificationActionUser{id: "9"}
	ownerRequest := authenticatedActionRequest(http.MethodGet, "/", owner)
	ownerContext := ctxbase.NewContext(ownerRequest, httptest.NewRecorder())
	accountToken, err := encodeTemporaryAction(
		&ctxnotification.Action[notificationActionPayload]{Context: ownerContext, ToastID: "account-toast"},
		invocation,
	)
	if err != nil {
		t.Fatalf("encode account action: %v", err)
	}
	claims, err := decodeTemporaryAction(config.From(nil), accountToken)
	if err != nil {
		t.Fatalf("decode account action: %v", err)
	}
	expiresIn := time.Until(time.UnixMilli(claims.ExpiresAt))
	if expiresIn < defaultTemporaryActionLifetime-time.Second || expiresIn > defaultTemporaryActionLifetime+time.Second {
		t.Fatalf("expected default temporary lifetime near %s, got %s", defaultTemporaryActionLifetime, expiresIn)
	}
	ownerActionRequest := authenticatedActionRequest(
		http.MethodPost,
		"/?token="+url.QueryEscape(accountToken),
		owner,
	)
	ownerActionContext, err := notificationActionContextFromRequest[notificationActionPayload](httptest.NewRecorder(), ownerActionRequest, invocation.Key)
	if err != nil {
		t.Fatalf("resolve account-bound action for its recipient: %v", err)
	}
	if ownerActionContext.Payload.ExportID != 7 || ownerActionContext.ActionID != invocation.ID {
		t.Fatalf("unexpected account-bound action context: %+v", ownerActionContext)
	}
	if _, err := notificationActionContextFromRequest[notificationActionPayload](httptest.NewRecorder(), ownerActionRequest, "another-action"); !errors.Is(err, ErrNotificationActionInvalid) {
		t.Fatalf("expected token to be bound to its registered action key, got %v", err)
	}
	otherRequest := authenticatedActionRequest(
		http.MethodPost,
		"/?token="+url.QueryEscape(accountToken),
		notificationActionUser{id: "10"},
	)
	if _, err := notificationActionContextFromRequest[notificationActionPayload](httptest.NewRecorder(), otherRequest, invocation.Key); !errors.Is(err, ErrNotificationActionNotFound) {
		t.Fatalf("expected another user's action to be unavailable, got %v", err)
	}

	anonymousContext := ctxbase.NewContext(httptest.NewRequest(http.MethodGet, "/", nil), httptest.NewRecorder())
	sessionToken, err := encodeTemporaryAction(
		&ctxnotification.Action[notificationActionPayload]{
			Context:            anonymousContext,
			ToastID:            "session-toast",
			RecipientSessionID: "owner-session",
		},
		invocation,
	)
	if err != nil {
		t.Fatalf("encode session action: %v", err)
	}
	otherSessionRequest := httptest.NewRequest(http.MethodPost, "/?token="+url.QueryEscape(sessionToken), nil)
	otherSessionRequest.AddCookie(&http.Cookie{Name: apptest.Config().AnonCookieName(), Value: "other-session"})
	if _, err := notificationActionContextFromRequest[notificationActionPayload](httptest.NewRecorder(), otherSessionRequest, invocation.Key); !errors.Is(err, ErrNotificationActionNotFound) {
		t.Fatalf("expected another session's action to be unavailable, got %v", err)
	}
}

func TestNotificationActionPublicAPIRejectsInvalidDefinitionsAndPayloads(t *testing.T) {
	resetNotificationActionRegistry(t)

	expectNotificationActionPanic(t, "callback cannot be nil", func() {
		NewAction[notificationActionPayload]("nil-callback", nil)
	})
	expectNotificationActionPanic(t, "key must contain", func() {
		NewAction("Invalid Key", func(*ctxnotification.Action[notificationActionPayload]) error { return nil })
	})
	expectNotificationActionPanic(t, "action cannot be nil", func() {
		Invoke(nil)
	})
	expectNotificationActionPanic(t, "action cannot be nil", func() {
		Register[notificationActionPayload](nil)
	})

	withoutCallback := NewAction("missing-callback", func(*ctxnotification.Action[notificationActionPayload]) error { return nil })
	withoutCallback.CallbackFn = nil
	expectNotificationActionPanic(t, "requires a callback", func() {
		Register(withoutCallback)
	})

	registered := Register(NewAction("payload-constraints", func(*ctxnotification.Action[notificationActionPayload]) error { return nil }))
	expectNotificationActionPanic(t, "already registered", func() {
		Register(NewAction("payload-constraints", func(*ctxnotification.Action[notificationActionPayload]) error { return nil }))
	})
	expectNotificationActionPanic(t, "at most one payload", func() {
		Invoke(registered, 1, 2)
	})
	expectNotificationActionPanic(t, "could not be encoded", func() {
		Invoke(registered, func() {})
	})
	// A payload's size depends on the data in it, so an oversized one leaves the
	// action off the notification instead of panicking the request.
	oversized := Invoke(registered, strings.Repeat("x", maxActionPayloadBytes))
	if oversized.Key != "" || oversized.ID != "" {
		t.Fatalf("an oversized payload produced an invocation: %+v", oversized)
	}
	if actions := New("Comment added").Actions(oversized, Invoke(registered)).ActionsArr; len(actions) != 1 || actions[0].Key != "payload-constraints" {
		t.Fatalf("expected only the valid invocation on the notification, got %+v", actions)
	}
}

// A button that can't be built, as one whose stored payload no longer fits
// its type, is left off its notification, and that was only logged: the app's
// ErrorReporter gets it, with the action's name.
func TestAButtonThatCannotBeBuiltIsReported(t *testing.T) {
	resetNotificationActionRegistry(t)
	previousReporter := apptest.Config().ErrorReporter
	t.Cleanup(func() { apptest.Config().ErrorReporter = previousReporter })
	var requests []*http.Request
	var reported []error
	apptest.Config().ErrorReporter = func(r *http.Request, err error) {
		requests, reported = append(requests, r), append(reported, err)
	}
	registered := Register(NewAction("open-export", func(*ctxnotification.Action[notificationActionPayload]) error { return nil }))
	recipient := notificationActionUser{id: "9"}
	ctx := ctxbase.NewContext(authenticatedActionRequest(http.MethodGet, "/", recipient), httptest.NewRecorder())

	record := &Record{ID: "stored", UserID: recipient.id, Actions: []ActionInvocation{{
		ID: "stored-action", Key: registered.GetName(), Payload: json.RawMessage(`{"exportId":`),
	}}}
	if resolved := ResolvePersistedActions(&ctx, record); len(resolved) != 0 {
		t.Fatalf("%d buttons built from a broken payload, want none", len(resolved))
	}
	if len(reported) != 1 || !strings.Contains(reported[0].Error(), "open-export") || requests[0] != ctx.Request {
		t.Errorf("reported %v with %v, want the button's failure with its request", reported, requests)
	}
}

func TestPersistedNotificationActionsOmitInvalidAndUnregisteredInvocations(t *testing.T) {
	resetNotificationActionRegistry(t)
	called := false
	registered := Register(NewAction("invalid-persisted-payload", func(*ctxnotification.Action[notificationActionPayload]) error {
		called = true
		return nil
	}))
	recipient := notificationActionUser{id: "9"}
	request := authenticatedActionRequest(http.MethodGet, "/", recipient)
	ctx := ctxbase.NewContext(request, httptest.NewRecorder())

	invalidPayload := &Record{
		ID:     "invalid-payload-notification",
		UserID: recipient.id,
		Actions: []ActionInvocation{{
			ID:      "invalid-payload-action",
			Key:     registered.GetName(),
			Payload: json.RawMessage(`{"exportId":`),
		}},
	}
	if resolved := ResolvePersistedActions(&ctx, invalidPayload); len(resolved) != 0 {
		t.Fatalf("expected invalid persisted payload to omit its action, got %d", len(resolved))
	}
	if called {
		t.Fatal("invalid persisted payload invoked its callback")
	}
	mux := http.NewServeMux()
	RegisterActionRoutes(wrapper.NewGeneralMux(mux))
	invalidRequest := withCentre(authenticatedActionRequest(
		http.MethodPost,
		"/ir/notifications/actions/invalid-persisted-payload/invoke?notification=invalid-payload-notification&action=invalid-payload-action",
		recipient,
	), &notificationActionCentre{record: invalidPayload})
	invalidResponse := httptest.NewRecorder()
	mux.ServeHTTP(invalidResponse, invalidRequest)
	if invalidResponse.Code >= 200 && invalidResponse.Code < 300 {
		t.Fatalf("expected invalid persisted action response, got %d", invalidResponse.Code)
	}
	if called {
		t.Fatal("invalid persisted payload invoked its callback through the route")
	}

	unregistered := &Record{
		ID:     "unregistered-action-notification",
		UserID: recipient.id,
		Actions: []ActionInvocation{{
			ID:      "unregistered-action",
			Key:     "not-registered",
			Payload: json.RawMessage(`{"exportId":7}`),
		}},
	}
	if resolved := ResolvePersistedActions(&ctx, unregistered); len(resolved) != 0 {
		t.Fatalf("expected unregistered action to be omitted, got %d", len(resolved))
	}
}

func TestRejectedTemporaryNotificationActionDoesNotInvokeCallback(t *testing.T) {
	configureNotificationActionSigning(t)
	resetNotificationActionRegistry(t)
	called := false
	registered := Register(NewAction("route-rejection", func(*ctxnotification.Action[notificationActionPayload]) error {
		called = true
		return nil
	}))
	mux := http.NewServeMux()
	RegisterActionRoutes(wrapper.NewGeneralMux(mux))

	invocation := Invoke(registered, notificationActionPayload{ExportID: 7})
	base := ctxbase.NewContext(httptest.NewRequest(http.MethodGet, "/", nil), httptest.NewRecorder())
	token, err := encodeTemporaryAction(
		&ctxnotification.Action[notificationActionPayload]{
			Context:            base,
			ToastID:            "route-rejection-toast",
			RecipientSessionID: "temporary-session",
		},
		invocation,
	)
	if err != nil {
		t.Fatalf("encode temporary action: %v", err)
	}
	request := httptest.NewRequest(
		http.MethodPost,
		"/ir/notifications/actions/route-rejection/invoke?token="+url.QueryEscape(token+"x"),
		nil,
	)
	request.AddCookie(&http.Cookie{Name: apptest.Config().AnonCookieName(), Value: "temporary-session"})
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	if response.Code >= 200 && response.Code < 300 {
		t.Fatalf("expected rejected temporary action response, got %d", response.Code)
	}
	if called {
		t.Fatal("rejected temporary action invoked its callback")
	}
}

func TestTemporaryNotificationActionCannotCrossPanelAuthorizationBoundaries(t *testing.T) {
	configureNotificationActionSigning(t)
	resetNotificationActionRegistry(t)

	called := false
	allowed := Register(NewAction("panel-authorized", func(*ctxnotification.Action[notificationActionPayload]) error {
		called = true
		return nil
	}).Authorize(auth.AllowWhen(func(ctx *ctxnotification.Action[notificationActionPayload]) bool {
		return ctx.PanelPath() == "/admin"
	})))
	other := Register(NewAction("different-panel-action", func(*ctxnotification.Action[notificationActionPayload]) error {
		t.Fatal("a token issued for another action invoked this callback")
		return nil
	}))

	mux := http.NewServeMux()
	RegisterActionRoutes(wrapper.NewGeneralMux(mux))
	base := ctxbase.NewContext(httptest.NewRequest(http.MethodGet, "/", nil), httptest.NewRecorder())
	token, err := encodeTemporaryAction(
		&ctxnotification.Action[notificationActionPayload]{
			Context:            base,
			ToastID:            "panel-token",
			RecipientSessionID: "panel-session",
		},
		Invoke(allowed, notificationActionPayload{ExportID: 7}),
	)
	if err != nil {
		t.Fatalf("encode panel-bound action: %v", err)
	}

	request := func(panelPath, actionKey string) *http.Request {
		target := notificationActionRoute(actionKey) + "?token=" + url.QueryEscape(token)
		r := httptest.NewRequest(http.MethodPost, target, nil)
		r.AddCookie(&http.Cookie{Name: apptest.Config().AnonCookieName(), Value: "panel-session"})
		return r.WithContext(context.WithValue(r.Context(), ctxkeys.PanelPath, panelPath))
	}

	wrongActionResponse := httptest.NewRecorder()
	mux.ServeHTTP(wrongActionResponse, request("/operator", other.GetName()))
	if wrongActionResponse.Code != http.StatusNotFound {
		t.Fatalf("expected a token used for another action to return 404, got %d", wrongActionResponse.Code)
	}

	lessPrivilegedResponse := httptest.NewRecorder()
	mux.ServeHTTP(lessPrivilegedResponse, request("/operator", allowed.GetName()))
	if lessPrivilegedResponse.Code != http.StatusForbidden {
		t.Fatalf("expected the destination panel authorization to return 403, got %d", lessPrivilegedResponse.Code)
	}
	if called {
		t.Fatal("a temporary action crossed the destination panel authorization boundary")
	}

	adminResponse := httptest.NewRecorder()
	mux.ServeHTTP(adminResponse, request("/admin", allowed.GetName()))
	if adminResponse.Code != http.StatusOK {
		t.Fatalf("expected the authorized panel action to return 200, got %d", adminResponse.Code)
	}
	if !called {
		t.Fatal("expected the authorized panel action callback to run")
	}
}

func TestPersistedNotificationActionCannotCrossPanelAuthorizationBoundaries(t *testing.T) {
	resetNotificationActionRegistry(t)

	called := false
	allowed := Register(NewAction("persisted-panel-authorized", func(*ctxnotification.Action[notificationActionPayload]) error {
		called = true
		return nil
	}).Authorize(auth.AllowWhen(func(ctx *ctxnotification.Action[notificationActionPayload]) bool {
		return ctx.PanelPath() == "/admin"
	})))
	other := Register(NewAction("different-persisted-action", func(*ctxnotification.Action[notificationActionPayload]) error {
		t.Fatal("an unattached persisted action invoked this callback")
		return nil
	}))
	record := &Record{
		ID:     "panel-persisted-notification",
		UserID: "9",
		Actions: []ActionInvocation{
			Invoke(allowed, notificationActionPayload{ExportID: 8}),
		},
	}
	centre := &notificationActionCentre{record: record}

	mux := http.NewServeMux()
	RegisterActionRoutes(wrapper.NewGeneralMux(mux))
	request := func(panelPath, actionKey string) *http.Request {
		target := notificationActionRoute(actionKey) +
			"?notification=" + url.QueryEscape(record.ID) +
			"&action=" + url.QueryEscape(record.Actions[0].ID)
		r := withCentre(authenticatedActionRequest(http.MethodPost, target, notificationActionUser{id: "9"}), centre)
		return r.WithContext(context.WithValue(r.Context(), ctxkeys.PanelPath, panelPath))
	}

	wrongActionResponse := httptest.NewRecorder()
	mux.ServeHTTP(wrongActionResponse, request("/operator", other.GetName()))
	if wrongActionResponse.Code != http.StatusNotFound {
		t.Fatalf("expected an unattached persisted action to return 404, got %d", wrongActionResponse.Code)
	}

	lessPrivilegedResponse := httptest.NewRecorder()
	mux.ServeHTTP(lessPrivilegedResponse, request("/operator", allowed.GetName()))
	if lessPrivilegedResponse.Code != http.StatusForbidden {
		t.Fatalf("expected the destination panel authorization to return 403, got %d", lessPrivilegedResponse.Code)
	}
	if called {
		t.Fatal("a persisted action crossed the destination panel authorization boundary")
	}

	adminResponse := httptest.NewRecorder()
	mux.ServeHTTP(adminResponse, request("/admin", allowed.GetName()))
	if adminResponse.Code != http.StatusOK {
		t.Fatalf("expected the authorized persisted action to return 200, got %d", adminResponse.Code)
	}
	if !called {
		t.Fatal("expected the authorized persisted action callback to run")
	}
}

func TestPersistedNotificationActionRejectsDifferentRecipientAndInvocation(t *testing.T) {
	record := &Record{
		ID:     "persisted-notification",
		UserID: "9",
		Actions: []ActionInvocation{{
			ID:      "persisted-action",
			Key:     "retry-export",
			Payload: json.RawMessage(`{"exportId":8}`),
		}},
	}
	centre := &notificationActionCentre{record: record}

	otherRequest := withCentre(authenticatedActionRequest(
		http.MethodPost,
		"/?notification=persisted-notification&action=persisted-action",
		notificationActionUser{id: "10"},
	), centre)
	if _, err := notificationActionContextFromRequest[notificationActionPayload](httptest.NewRecorder(), otherRequest, "retry-export"); !errors.Is(err, ErrPersistedNotificationNotFound) {
		t.Fatalf("expected another user's persisted action to be unavailable, got %v", err)
	}

	wrongActionRequest := withCentre(authenticatedActionRequest(
		http.MethodPost,
		"/?notification=persisted-notification&action=another-action",
		notificationActionUser{id: "9"},
	), centre)
	if _, err := notificationActionContextFromRequest[notificationActionPayload](httptest.NewRecorder(), wrongActionRequest, "retry-export"); !errors.Is(err, ErrNotificationActionNotFound) {
		t.Fatalf("expected an unattached persisted action to be unavailable, got %v", err)
	}
}

func configureNotificationActionSigning(t *testing.T) {
	t.Helper()
	previousAppKey := apptest.Config().AppKey
	apptest.Config().AppKey = base64.StdEncoding.EncodeToString([]byte("01234567890123456789012345678901"))
	t.Cleanup(func() {
		apptest.Config().AppKey = previousAppKey
	})
}

func signedTemporaryActionClaims(t *testing.T, claims temporaryActionClaims) string {
	t.Helper()
	data, err := json.Marshal(claims)
	if err != nil {
		t.Fatalf("encode temporary action claims: %v", err)
	}
	return signedTemporaryActionData(t, data)
}

func signedTemporaryActionData(t *testing.T, data []byte) string {
	t.Helper()
	signature, err := signTemporaryAction(config.From(nil), data)
	if err != nil {
		t.Fatalf("sign temporary action claims: %v", err)
	}
	return base64.RawURLEncoding.EncodeToString(data) + "." + base64.RawURLEncoding.EncodeToString(signature)
}

func resetNotificationActionRegistry(t *testing.T) {
	t.Helper()
	notificationActions.Lock()
	previous := notificationActions.values
	notificationActions.values = make(map[string]registeredAction)
	notificationActions.Unlock()
	t.Cleanup(func() {
		notificationActions.Lock()
		notificationActions.values = previous
		notificationActions.Unlock()
	})
}

func expectNotificationActionPanic(t *testing.T, expected string, fn func()) {
	t.Helper()
	defer func() {
		value := recover()
		if value == nil {
			t.Fatalf("expected panic containing %q", expected)
		}
		if message := fmt.Sprint(value); !strings.Contains(message, expected) {
			t.Fatalf("expected panic containing %q, got %q", expected, message)
		}
	}()
	fn()
}

func actionPostPath(t *testing.T, html string) string {
	t.Helper()
	document, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		t.Fatalf("parse notification HTML: %v", err)
	}
	path, ok := document.Find("[data-notification-action=retry]").Attr("hx-post")
	if !ok {
		t.Fatalf("notification action button was not rendered: %s", html)
	}
	return path
}

// withCentre returns r carrying centre, as an app's request carries its own.
func withCentre(r *http.Request, centre PersistedCentre) *http.Request {
	return r.WithContext(NewCentreContext(r.Context(), centre))
}

func authenticatedActionRequest(method, target string, account user.IUser) *http.Request {
	request := httptest.NewRequest(method, target, nil)
	requestContext := context.WithValue(request.Context(), ctxkeys.User, account)
	return request.WithContext(requestContext)
}
