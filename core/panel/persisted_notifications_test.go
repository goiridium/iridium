package panel

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/core/auth/user"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/notification/slicestore"
	"github.com/goiridium/iridium/network/sse"
	"github.com/gorilla/sessions"
)

type persistedRouteUser struct{ id string }

func (u persistedRouteUser) GetID() string                              { return u.id }
func (u persistedRouteUser) GetIdentifier() string                      { return "test" }
func (u persistedRouteUser) GetPasswordHash() string                    { return "" }
func (u persistedRouteUser) GetByID(string) (user.IUser, error)         { return u, nil }
func (u persistedRouteUser) GetByIdentifier(string) (user.IUser, error) { return u, nil }

func TestPersistedNotificationRoutesEnforceCurrentUserOwnership(t *testing.T) {
	sse.GlobalBroker = nil
	records := []*notification.Record{
		{ID: "mine", UserID: "1", Title: "Mine", Type: "info", CreatedAt: time.Now().UTC()},
		{ID: "theirs", UserID: "2", Title: "Secret", Type: "danger", CreatedAt: time.Now().UTC()},
	}
	centre := notification.NewPersistedCentre(slicestore.New(&records, nil), func() *notification.Record {
		return &notification.Record{}
	})
	p := New(http.NewServeMux()).PersistedNotifications(centre)

	listRequest := authenticatedNotificationRequest(http.MethodGet, "/ir/notifications", "1")
	listResponse := httptest.NewRecorder()
	p.persistedNotificationList(listResponse, listRequest)
	if listResponse.Code != http.StatusOK {
		t.Fatalf("expected list response 200, got %d", listResponse.Code)
	}
	if body := listResponse.Body.String(); !strings.Contains(body, "Mine") || !strings.Contains(body, "1 notification") || strings.Contains(body, "Secret") {
		t.Fatalf("list did not preserve recipient isolation: %s", body)
	}

	deleteRequest := authenticatedNotificationRequest(http.MethodPost, "/ir/notifications/theirs/delete", "1")
	deleteRequest.SetPathValue("id", "theirs")
	deleteResponse := httptest.NewRecorder()
	p.persistedNotificationDelete(deleteResponse, deleteRequest)
	if deleteResponse.Code != http.StatusNotFound {
		t.Fatalf("expected cross-user delete to return 404, got %d", deleteResponse.Code)
	}
	if len(records) != 2 {
		t.Fatalf("cross-user delete changed the store: %+v", records)
	}

	readRequest := authenticatedNotificationRequest(http.MethodPost, "/ir/notifications/mine/read", "1")
	readRequest.SetPathValue("id", "mine")
	readResponse := httptest.NewRecorder()
	p.persistedNotificationMarkRead(readResponse, readRequest)
	if readResponse.Code != http.StatusNoContent {
		t.Fatalf("expected owned mark-read response 204, got %d", readResponse.Code)
	}
	if records[0].ReadAt == nil {
		t.Fatal("expected owned notification to be marked read")
	}
	if readResponse.Header().Get("HX-Trigger") != "persisted-notifications-changed" {
		t.Fatal("expected mutation to refresh the notification UI")
	}
}

func TestPersistedNotificationRoutesRejectMissingUser(t *testing.T) {
	auth.Store = sessions.NewCookieStore([]byte("test-secret"))
	request := httptest.NewRequest(http.MethodGet, "/ir/notifications", nil)
	response := httptest.NewRecorder()
	if _, ok := persistedNotificationUserID(response, request); ok {
		t.Fatal("expected missing user to be rejected")
	}
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", response.Code)
	}
}

func authenticatedNotificationRequest(method, target string, userID string) *http.Request {
	request := httptest.NewRequest(method, target, nil)
	ctx := context.WithValue(request.Context(), ctxkeys.User, user.IUser(persistedRouteUser{id: userID}))
	return request.WithContext(ctx)
}

type inboxRequestKey struct{}

// contextRecordingStore is the slice store, noting the request value each
// call's context carries.
type contextRecordingStore struct {
	*slicestore.Store[*notification.Record]
	seen []any
}

func (s *contextRecordingStore) List(ctx context.Context, userID string, limit int) ([]*notification.Record, error) {
	s.seen = append(s.seen, ctx.Value(inboxRequestKey{}))
	return s.Store.List(ctx, userID, limit)
}

func (s *contextRecordingStore) Count(ctx context.Context, userID string) (int64, error) {
	s.seen = append(s.seen, ctx.Value(inboxRequestKey{}))
	return s.Store.Count(ctx, userID)
}

func (s *contextRecordingStore) UnreadCount(ctx context.Context, userID string) (int64, error) {
	s.seen = append(s.seen, ctx.Value(inboxRequestKey{}))
	return s.Store.UnreadCount(ctx, userID)
}

func (s *contextRecordingStore) MarkAllRead(ctx context.Context, userID string, readAt time.Time) error {
	s.seen = append(s.seen, ctx.Value(inboxRequestKey{}))
	return s.Store.MarkAllRead(ctx, userID, readAt)
}

// The inbox's routes run the store in the request's context, so a store can
// find a request-scoped database there and stop when the request ends.
func TestPersistedNotificationRoutesRunTheStoreInTheRequestsContext(t *testing.T) {
	sse.GlobalBroker = nil
	records := []*notification.Record{{ID: "mine", UserID: "1", Title: "Mine", Type: "info", CreatedAt: time.Now().UTC()}}
	store := &contextRecordingStore{Store: slicestore.New(&records, nil)}
	p := New(http.NewServeMux()).PersistedNotifications(notification.NewPersistedCentre[*notification.Record](store, func() *notification.Record {
		return &notification.Record{}
	}))

	for _, route := range []struct {
		method, target string
		handle         http.HandlerFunc
	}{
		{http.MethodGet, "/ir/notifications", p.persistedNotificationList},
		{http.MethodGet, "/ir/notifications/count", p.persistedNotificationCount},
		{http.MethodPost, "/ir/notifications/read-all", p.persistedNotificationMarkAllRead},
	} {
		request := authenticatedNotificationRequest(route.method, route.target, "1")
		request = request.WithContext(context.WithValue(request.Context(), inboxRequestKey{}, "this request"))
		response := httptest.NewRecorder()
		route.handle(response, request)
		if response.Code >= http.StatusBadRequest {
			t.Fatalf("%s %s answered %d", route.method, route.target, response.Code)
		}
	}
	if len(store.seen) != 4 {
		t.Fatalf("the store was called %d times, want 4 (list, count, unread count, mark all read)", len(store.seen))
	}
	for _, value := range store.seen {
		if value != "this request" {
			t.Fatalf("the store saw %v in its context, want the request's value each time", store.seen)
		}
	}
}
